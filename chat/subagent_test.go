package chat

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	answerReply   = `{"message":{"content":"the answer"},"done":true,"prompt_eval_count":20,"eval_count":10}`
	toolCallReply = `{"message":{"content":"","tool_calls":[{"function":{"name":"echo","arguments":{"text":"hi"}}}]},"done":true,"prompt_eval_count":10,"eval_count":5}`
	modelInfo     = `{"model_info":{"general.architecture":"test","test.context_length":8192}}`
)

type modelServer struct {
	mu      sync.Mutex
	replies []string
}

func (s *modelServer) reply() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	reply := s.replies[0]
	if len(s.replies) > 1 {
		s.replies = s.replies[1:]
	}
	return reply
}

func newModelServer(t *testing.T, replies ...string) *llm.LLM {
	t.Helper()
	recorder := &modelServer{replies: replies}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/chat" {
			_, _ = io.WriteString(w, modelInfo)
			return
		}
		_, _ = io.WriteString(w, recorder.reply())
	}))
	t.Cleanup(server.Close)

	model, err := llm.New(llm.Config{Provider: llm.ProviderOllama, BaseURL: server.URL})
	require.NoError(t, err)
	return model
}

func newEchoToolBox(t *testing.T) *tools.ToolBox {
	t.Helper()
	echoTool := llm.Tool{
		Name:        "echo",
		Description: "Echoes text",
		Schema:      tools.NewObjectBuilder().String("text", "the text", true).Build(),
	}
	toolBox := tools.NewToolBox()
	err := toolBox.Add(echoTool, func(_ context.Context, _ map[string]any) (string, error) {
		return "echoed", nil
	})
	require.NoError(t, err)
	return toolBox
}

func newSubagentManager(t *testing.T, replies ...string) *subagent.Manager {
	t.Helper()
	manager := subagent.NewManager()
	err := manager.Register(subagent.Config{
		Name:    "explore",
		LLM:     newModelServer(t, replies...),
		Agent:   agent.Config{Model: "test"},
		ToolBox: newEchoToolBox(t),
	})
	require.NoError(t, err)
	return manager
}

type statusRecorder struct {
	mu    sync.Mutex
	core  *Chat
	texts []string
}

func (r *statusRecorder) Changed() {
	text := r.core.status().Subagents
	r.mu.Lock()
	r.texts = append(r.texts, text)
	r.mu.Unlock()
}

func (r *statusRecorder) Quit() {}

func (r *statusRecorder) recorded() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.texts)
}

func TestWithSubagentsShowsTheRunInProgress(t *testing.T) {
	// given
	manager := newSubagentManager(t, toolCallReply, answerReply)
	c, _ := newTestChat(t, &mockedAgentBackend{}, WithSubagents(manager))
	recorder := &statusRecorder{core: c}
	c.SetObserver(recorder)

	// when
	_, err := manager.Run(t.Context(), "explore", "find the parser")

	// then
	require.NoError(t, err)
	expected := []string{
		"sub-agents: 1",
		"sub-agents: 1 (15 tokens)",
		"sub-agents: 1 (30 tokens)",
		"sub-agents: 0",
	}
	assert.Equal(t, expected, recorder.recorded())
}

func TestWithSubagentsRemovesARunThatFails(t *testing.T) {
	// given
	manager := newSubagentManager(t, `{"error":"model overloaded"}`)
	c, _ := newTestChat(t, &mockedAgentBackend{}, WithSubagents(manager))

	// when
	_, err := manager.Run(t.Context(), "explore", "find the parser")

	// then
	require.Error(t, err)
	assert.Equal(t, "sub-agents: 0", c.status().Subagents)
}

func TestWithSubagentsFollowsRunsInParallel(t *testing.T) {
	// given
	const runs = 10
	manager := newSubagentManager(t, answerReply)
	c, _ := newTestChat(t, &mockedAgentBackend{}, WithSubagents(manager))
	recorder := &statusRecorder{core: c}
	c.SetObserver(recorder)
	var wg sync.WaitGroup

	// when
	for range runs {
		wg.Go(func() {
			_, err := manager.Run(t.Context(), "explore", "find the parser")
			assert.NoError(t, err)
		})
	}
	wg.Wait()

	// then
	assert.Len(t, recorder.recorded(), 3*runs)
	assert.Equal(t, "sub-agents: 0", c.status().Subagents)
}

func TestStatusHasNoSubagentsWithoutWithSubagents(t *testing.T) {
	// when
	c, _ := newTestChat(t, &mockedAgentBackend{})

	// then
	assert.Empty(t, c.status().Subagents)
}

func TestWithSubagentsIgnoresANilManager(t *testing.T) {
	// when
	c, _ := newTestChat(t, &mockedAgentBackend{}, WithSubagents(nil))

	// then
	assert.Empty(t, c.status().Subagents)
}

func TestStatusShowsTheRunningSubagents(t *testing.T) {
	tests := []struct {
		name     string
		events   func(fb subagentFeedback)
		expected string
	}{
		{
			name:     "no run",
			events:   func(subagentFeedback) {},
			expected: "sub-agents: 0",
		},
		{
			name: "a run without a reply has no tokens",
			events: func(fb subagentFeedback) {
				fb.SubagentStarted("run-1", "reviewer")
			},
			expected: "sub-agents: 1",
		},
		{
			name: "two runs of the same sub-agent add up",
			events: func(fb subagentFeedback) {
				fb.SubagentStarted("run-1", "reviewer")
				fb.SubagentStarted("run-2", "reviewer")
				fb.TokensUsed("run-1", "reviewer", 50_120, 0)
				fb.TokensUsed("run-2", "reviewer", 40_000, 0)
			},
			expected: "sub-agents: 2 (90.12K tokens)",
		},
		{
			name: "a second reply replaces the tokens of its run",
			events: func(fb subagentFeedback) {
				fb.SubagentStarted("run-1", "reviewer")
				fb.TokensUsed("run-1", "reviewer", 15, 0)
				fb.TokensUsed("run-1", "reviewer", 12_300, 9_840)
			},
			expected: "sub-agents: 1 (12.30K tokens)",
		},
		{
			name: "a tool call changes nothing",
			events: func(fb subagentFeedback) {
				fb.SubagentStarted("run-1", "reviewer")
				fb.ToolCalled("run-1", "reviewer", "read")
			},
			expected: "sub-agents: 1",
		},
		{
			name: "a finished run leaves the other one",
			events: func(fb subagentFeedback) {
				fb.SubagentStarted("run-1", "reviewer")
				fb.SubagentStarted("run-2", "explore")
				fb.TokensUsed("run-1", "reviewer", 50_120, 0)
				fb.TokensUsed("run-2", "explore", 1_500, 0)
				fb.SubagentFinished("run-1", "reviewer", nil)
			},
			expected: "sub-agents: 1 (1.50K tokens)",
		},
		{
			name: "all runs finished, one with an error",
			events: func(fb subagentFeedback) {
				fb.SubagentStarted("run-1", "reviewer")
				fb.SubagentStarted("run-2", "explore")
				fb.TokensUsed("run-1", "reviewer", 50_120, 0)
				fb.SubagentFinished("run-2", "explore", errors.New("boom"))
				fb.SubagentFinished("run-1", "reviewer", nil)
			},
			expected: "sub-agents: 0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			c, _ := newTestChat(t, &mockedAgentBackend{}, WithSubagents(subagent.NewManager()))

			// when
			tc.events(subagentFeedback{c})

			// then
			assert.Equal(t, tc.expected, c.status().Subagents)
		})
	}
}

func TestSubagentEventsNotifyTheObserver(t *testing.T) {
	tests := []struct {
		name  string
		event func(fb subagentFeedback)
	}{
		{name: "started", event: func(fb subagentFeedback) { fb.SubagentStarted("run-1", "explore") }},
		{name: "tokens used", event: func(fb subagentFeedback) { fb.TokensUsed("run-1", "explore", 15, 0) }},
		{name: "finished", event: func(fb subagentFeedback) { fb.SubagentFinished("run-1", "explore", nil) }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			c, obs := newTestChat(t, &mockedAgentBackend{}, WithSubagents(subagent.NewManager()))

			// when
			tc.event(subagentFeedback{c})

			// then
			obs.mu.Lock()
			changes := obs.changes
			obs.mu.Unlock()
			assert.Equal(t, 1, changes)
		})
	}
}
