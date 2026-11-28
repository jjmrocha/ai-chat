package chat

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolCallAndReturnBecomeOneLine(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)
	agentFeedback{c}.ToolCalled("read", map[string]any{"path": "a.go"})

	// when
	agentFeedback{c}.ToolReturned("read", "contents", nil, 3*time.Millisecond)

	// then
	lines := transcript(c)
	require.Len(t, lines, 1)
	assert.Equal(t, Activity, lines[0].Kind)
	assert.Equal(t, `read(path="a.go")`, lines[0].Text)
	assert.Equal(t, "contents · 3ms", lines[0].Detail)
}

func TestToolReturnedWithoutPendingCallIsDropped(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)

	// when
	agentFeedback{c}.ToolReturned("read", "ok", nil, time.Millisecond)

	// then
	assert.Zero(t, len(transcript(c)))
}

func TestTokensUsedUpdatesStatus(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, obs := newTestChat(t, backend)

	// when
	agentFeedback{c}.TokensUsed(120, 0)

	// then
	assert.Equal(t, 120, c.status().Tokens)
	obs.mu.Lock()
	changes := obs.changes
	obs.mu.Unlock()
	assert.Equal(t, 1, changes)
}

func TestPendingToolIsClearedAfterReturn(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)
	agentFeedback{c}.ToolCalled("read", nil)
	require.Equal(t, Progress{Stage: RunningTool, Detail: "read()"}, c.Progress())

	// when
	agentFeedback{c}.ToolReturned("read", "ok", nil, time.Millisecond)

	// then
	assert.Equal(t, Progress{}, c.Progress())
}

func TestSessionResumedReplaysTheConversationBeforeTheNotice(t *testing.T) {
	// given
	backend := &mockedAgentBackend{messages: []llm.Message{
		llm.UserMessage{Content: "first question"},
		llm.AssistantMessage{Content: "first answer"},
		llm.UserMessage{Content: "second question"},
		llm.AssistantMessage{Content: "second answer"},
	}}
	c, _ := newTestChat(t, backend)

	// when
	agentFeedback{c}.SessionResumed("abc")

	// then
	assert.Equal(t, []Line{
		{Kind: User, Text: "first question"},
		{Kind: Reply, Text: "first answer"},
		{Kind: User, Text: "second question"},
		{Kind: Reply, Text: "second answer"},
		{Kind: Info, Text: "Session abc resumed."},
	}, transcript(c))
}

func TestSessionResumedSkipsToolTurns(t *testing.T) {
	// given
	backend := &mockedAgentBackend{messages: []llm.Message{
		llm.UserMessage{Content: "read it"},
		llm.AssistantMessage{
			Content:   "reading",
			ToolCalls: []llm.ToolCall{{ID: "1", Name: "read_file"}},
		},
		llm.ToolMessage{ToolCallID: "1", ToolName: "read_file", Content: "data"},
		llm.AssistantMessage{Content: "done"},
	}}
	c, _ := newTestChat(t, backend)

	// when
	agentFeedback{c}.SessionResumed("abc")

	// then
	assert.Equal(t, []Line{
		{Kind: User, Text: "read it"},
		{Kind: Reply, Text: "done"},
		{Kind: Info, Text: "Session abc resumed."},
	}, transcript(c))
}

func TestSessionResumedShowsTheLastResponseTokens(t *testing.T) {
	// given
	backend := &mockedAgentBackend{messages: []llm.Message{
		llm.UserMessage{Content: "read it"},
		llm.AssistantMessage{Content: "first", Stats: llm.Stats{TotalTokens: 100}},
		llm.UserMessage{Content: "again"},
		llm.AssistantMessage{
			ToolCalls: []llm.ToolCall{{ID: "1", Name: "read_file"}},
			Stats:     llm.Stats{TotalTokens: 250},
		},
		llm.ToolMessage{ToolCallID: "1", ToolName: "read_file", Content: "data"},
	}}
	c, _ := newTestChat(t, backend)

	// when
	agentFeedback{c}.SessionResumed("abc")

	// then
	assert.Equal(t, 250, c.status().Tokens)
}

func TestSessionResumedWithoutAResponseShowsZeroTokens(t *testing.T) {
	// given
	backend := &mockedAgentBackend{messages: []llm.Message{
		llm.UserMessage{Content: "unanswered"},
	}}
	c, _ := newTestChat(t, backend)
	c.setTokens(42)

	// when
	agentFeedback{c}.SessionResumed("abc")

	// then
	assert.Equal(t, 0, c.status().Tokens)
}

func TestTurnClosesAnUnreturnedToolCall(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)
	agentFeedback{c}.ToolCalled("hang", nil)

	// when
	c.Submit("go")
	c.Wait()

	// then
	var activity []Line
	for _, ln := range transcript(c) {
		if ln.Kind == Activity {
			activity = append(activity, ln)
		}
	}
	require.Len(t, activity, 1)
	assert.Equal(t, "hang()", activity[0].Text)
	assert.Equal(t, "(no result)", activity[0].Detail)
	assert.Empty(t, c.Progress().Detail)
}

func TestInterimTextBecomesReplyLine(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)

	// when
	agentFeedback{c}.InterimTextReceived("Let me check the config.")

	// then
	lines := transcript(c)
	require.Len(t, lines, 1)
	assert.Equal(t, Reply, lines[0].Kind)
	assert.Equal(t, "Let me check the config.", lines[0].Text)
}

func TestBlankInterimTextIsDropped(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "empty", content: ""},
		{name: "whitespace only", content: "  \n\t"},
		{name: "escape sequences only", content: "\x1b[31m\x1b[0m"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			backend := &mockedAgentBackend{}
			c, _ := newTestChat(t, backend)

			// when
			agentFeedback{c}.InterimTextReceived(tc.content)

			// then
			assert.Zero(t, len(transcript(c)))
		})
	}
}

func TestToolErrorWithAnEscapeSequenceIsFullyStripped(t *testing.T) {
	// given
	c, _ := newTestChat(t, &mockedAgentBackend{})
	agentFeedback{c}.ToolCalled("read", map[string]any{})

	// when
	agentFeedback{c}.ToolReturned("read", "", errors.New("refused \x1b[2J\x07now"), 300*time.Millisecond)

	// then
	lines := transcript(c)
	require.Len(t, lines, 1)
	assert.Equal(t, "✗ refused now · 300ms", lines[0].Detail)
}

func TestContextCompactionFailedIsSilentWhenCancelled(t *testing.T) {
	testCases := []struct {
		name string
		err  error
	}{
		{name: "cancel cause from an HTTP/1 request", err: fmt.Errorf("compact: %w", errCancelled)},
		{name: "context.Canceled from an HTTP/2 request or a retry", err: fmt.Errorf("compact: %w", context.Canceled)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			c, _ := newTestChat(t, &mockedAgentBackend{})

			// when
			agentFeedback{c}.ContextCompactionFailed(tc.err)

			// then
			assert.Empty(t, transcript(c))
		})
	}
}
