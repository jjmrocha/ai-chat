package chat

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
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
	agentFeedback{c}.ToolCalled("call-1", "read", map[string]any{"path": "a.go"})

	// when
	agentFeedback{c}.ToolReturned("call-1", "read", "contents", nil, 3*time.Millisecond)

	// then
	lines := transcript(c)
	require.Len(t, lines, 1)
	assert.Equal(t, Activity, lines[0].Kind)
	assert.Equal(t, `read(path="a.go")`, lines[0].Text)
	assert.Equal(t, "contents · 3ms", lines[0].Detail)
}

func TestParallelToolCallsAreShownWithTheirOwnResults(t *testing.T) {
	tests := []struct {
		name     string
		events   func(fb agentFeedback)
		expected []Line
	}{
		{
			name: "in the order that they finish",
			events: func(fb agentFeedback) {
				fb.ToolCalled("call-1", "subagent", map[string]any{"agent": "reviewer"})
				fb.ToolCalled("call-2", "read", map[string]any{"path": "a.go"})
				fb.ToolCalled("call-3", "grep", map[string]any{"pattern": "TODO"})
				fb.ToolReturned("call-2", "read", "contents", nil, 3*time.Millisecond)
				fb.ToolReturned("call-3", "grep", "", errors.New("bad pattern"), 20*time.Millisecond)
				fb.ToolReturned("call-1", "subagent", "no findings", nil, 2*time.Second)
			},
			expected: []Line{
				{Kind: Activity, Text: `read(path="a.go")`, Detail: "contents · 3ms"},
				{Kind: Activity, Text: `grep(pattern="TODO")`, Detail: "✗ bad pattern · 20ms"},
				{Kind: Activity, Text: `subagent(agent="reviewer")`, Detail: "no findings · 2s"},
			},
		},
		{
			name: "two calls to the same tool",
			events: func(fb agentFeedback) {
				fb.ToolCalled("call-1", "read", map[string]any{"path": "a.go"})
				fb.ToolCalled("call-2", "read", map[string]any{"path": "b.go"})
				fb.ToolReturned("call-2", "read", "package b", nil, 0)
				fb.ToolReturned("call-1", "read", "package a", nil, 0)
			},
			expected: []Line{
				{Kind: Activity, Text: `read(path="b.go")`, Detail: "package b"},
				{Kind: Activity, Text: `read(path="a.go")`, Detail: "package a"},
			},
		},
		{
			name: "two calls with the same id are both shown",
			events: func(fb agentFeedback) {
				fb.ToolCalled("call-1", "read", nil)
				fb.ToolCalled("call-1", "grep", nil)
				fb.ToolReturned("call-1", "read", "contents", nil, 0)
				fb.ToolReturned("call-1", "grep", "match", nil, 0)
			},
			expected: []Line{
				{Kind: Activity, Text: "read()", Detail: "contents"},
				{Kind: Activity, Text: "grep()", Detail: "match"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			c, _ := newTestChat(t, &mockedAgentBackend{})

			// when
			tc.events(agentFeedback{c})

			// then
			assert.Equal(t, tc.expected, transcript(c))
		})
	}
}

func TestToolCallsFromManyGoroutinesLoseNoLine(t *testing.T) {
	// given
	const calls = 50
	c, _ := newTestChat(t, &mockedAgentBackend{})
	fb := agentFeedback{c}
	expected := make([]Line, calls)
	var wg sync.WaitGroup

	// when
	for i := range calls {
		id := strconv.Itoa(i)
		expected[i] = Line{Kind: Activity, Text: "tool-" + id + "()", Detail: "result " + id}
		wg.Go(func() {
			fb.ToolCalled(id, "tool-"+id, nil)
			fb.ToolReturned(id, "tool-"+id, "result "+id, nil, 0)
		})
	}
	wg.Wait()

	// then
	assert.ElementsMatch(t, expected, transcript(c))
	assert.Equal(t, Progress{}, c.Progress())
}

func TestToolReturnedWithoutARunningCallIsDropped(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)

	// when
	agentFeedback{c}.ToolReturned("call-1", "read", "ok", nil, time.Millisecond)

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

func TestToolIsNoLongerRunningAfterItReturns(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)
	agentFeedback{c}.ToolCalled("call-1", "read", nil)
	require.Equal(t, Progress{Stage: RunningTool, Detail: "read()", ToolCalls: 1}, c.Progress())

	// when
	agentFeedback{c}.ToolReturned("call-1", "read", "ok", nil, time.Millisecond)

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
	agentFeedback{c}.ToolCalled("call-1", "read", map[string]any{})

	// when
	agentFeedback{c}.ToolReturned("call-1", "read", "", errors.New("refused \x1b[2J\x07now"), 300*time.Millisecond)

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
