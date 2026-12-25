package ui

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jjmrocha/ai-chat/chat"
)

type blockedLLM struct{ release chan struct{} }

func (b blockedLLM) Chat(ctx context.Context, _ llm.ChatRequest) (*llm.AssistantMessage, error) {
	select {
	case <-b.release:
		return &llm.AssistantMessage{Content: "Lisbon"}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (blockedLLM) ModelInfo(_ context.Context, model string) (llm.ModelInfo, error) {
	return llm.ModelInfo{Name: model}, nil
}

func newTestCore(t *testing.T) (core *chat.Chat, release chan struct{}) {
	t.Helper()
	client := blockedLLM{release: make(chan struct{})}
	ag, err := agent.New(t.Context(), agent.Config{Model: "test"}, client)
	require.NoError(t, err)
	core = chat.New("TEST", ag, chat.WithClearCommand())
	ag.StartSession(agent.SessionConfig{Prompt: "You know capitals."})
	return core, client.release
}

func startTestRun(t *testing.T, core *chat.Chat, opts ...tea.ProgramOption) (screen func() string, ended <-chan error) {
	t.Helper()
	in, keys := io.Pipe()
	t.Cleanup(func() { _ = keys.Close() })
	out := &syncBuffer{}
	result := make(chan error, 1)
	opts = append(opts, tea.WithInput(in), tea.WithOutput(out), tea.WithWindowSize(80, 24))
	go func() { result <- run(t.Context(), core, opts...) }()
	return func() string { return ansi.Strip(out.String()) }, result
}

// The message after a printedMsg proves that the model has handled the printedMsg.
func signalAfterFirstPrint() (option tea.ProgramOption, handled <-chan struct{}) {
	signal := make(chan struct{})
	printed, signalled := false, false
	return tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
		if printed && !signalled {
			signalled = true
			close(signal)
		}
		if _, ok := msg.(printedMsg); ok {
			printed = true
		}
		return msg
	}), signal
}

func requireOnScreen(t *testing.T, screen func() string, text string) {
	t.Helper()
	require.Eventually(t, func() bool { return strings.Contains(screen(), text) }, waitingTimeout, time.Millisecond)
}

func requireEnded(t *testing.T, ended <-chan error) {
	t.Helper()
	select {
	case err := <-ended:
		require.NoError(t, err)
	case <-time.After(waitingTimeout):
		t.Fatal("the program did not end after /exit")
	}
}

func TestRunPrintsTheReplyWhenItArrives(t *testing.T) {
	// given
	core, release := newTestCore(t)
	option, questionPrinted := signalAfterFirstPrint()
	screen, ended := startTestRun(t, core, option)
	core.Submit("capital of Portugal?")
	returnsWithin(t, func() { <-questionPrinted })

	// when
	close(release)

	// then
	requireOnScreen(t, screen, "Lisbon")
	core.Submit("/exit")
	requireEnded(t, ended)
}

func TestRunPrintsTheReplyBeforeAQueuedCommandTakesEffect(t *testing.T) {
	tests := []struct {
		name     string
		queued   []string
		expected []string
	}{
		{name: "exit", queued: []string{"/exit"}, expected: []string{"Lisbon"}},
		{name: "clear, then exit", queued: []string{"/clear", "/exit"}, expected: []string{"Lisbon", "Context cleared."}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			core, release := newTestCore(t)
			screen, ended := startTestRun(t, core)
			core.Submit("capital of Portugal?")
			for _, command := range tc.queued {
				core.Submit(command)
			}
			requireOnScreen(t, screen, "❯ capital of Portugal?")

			// when
			close(release)

			// then
			requireEnded(t, ended)
			for _, text := range tc.expected {
				assert.Contains(t, screen(), text)
			}
		})
	}
}
