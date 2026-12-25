package chat

import (
	"slices"
	"strings"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
)

var _ agent.Feedback = agentFeedback{}

type toolCall struct {
	id    string
	text  string
	start time.Time
}

type agentFeedback struct{ c *Chat }

func (f agentFeedback) ToolCalled(callID, name string, args map[string]any) {
	text := sanitize(formatToolCall(name, args))
	f.c.mutate(func() {
		call := toolCall{id: callID, text: text, start: f.c.now()}
		f.c.runningTools = append(f.c.runningTools, call)
	})
}

func (f agentFeedback) ToolReturned(callID, _ string, result string, err error, elapsed time.Duration) {
	call, ok := f.c.removeToolCall(callID)
	if !ok {
		return
	}

	f.c.appendLine(Line{Kind: Activity, Text: call.text, Detail: formatToolResult(result, err, elapsed)})
}

func (f agentFeedback) InterimTextReceived(content string) {
	text := sanitize(content)
	if strings.TrimSpace(text) == "" {
		return
	}

	f.c.append(Reply, text)
}

func (f agentFeedback) TokensUsed(totalTokens, _ int) { f.c.setTokens(totalTokens) }

func (f agentFeedback) ContextCompacted() { f.c.append(Info, "Context compacted.") }

func (f agentFeedback) ContextCompactionFailed(err error) {
	if isCancellation(err) || f.c.commandRunning() {
		return
	}
	f.c.append(Error, "Context compaction failed; will retry after the next turn.")
}

func (f agentFeedback) SessionReset() {}

func (f agentFeedback) SessionStarted() {}

func (f agentFeedback) SessionResumed(sessionID string) {
	messages := f.c.agent.Messages()
	for _, msg := range messages {
		f.c.replay(msg)
	}

	f.c.setTokens(lastTotalTokens(messages))
	f.c.append(Info, "Session "+sessionID+" resumed.")
}

func (f agentFeedback) SessionClosed() {}

func (c *Chat) removeToolCall(callID string) (toolCall, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	i := slices.IndexFunc(c.runningTools, func(call toolCall) bool { return call.id == callID })
	if i < 0 {
		return toolCall{}, false
	}

	call := c.runningTools[i]
	c.runningTools = slices.Delete(c.runningTools, i, i+1)
	c.stageStart = c.now()

	return call, true
}

func (c *Chat) setTokens(totalTokens int) {
	c.mutate(func() { c.lastTokens = totalTokens })
}

func (c *Chat) replay(msg llm.Message) {
	switch m := msg.(type) {
	case llm.UserMessage:
		c.append(User, m.Content)
	case llm.AssistantMessage:
		if len(m.ToolCalls) == 0 {
			c.append(Reply, m.Content)
		}
	}
}

func lastTotalTokens(messages []llm.Message) int {
	for _, msg := range slices.Backward(messages) {
		if m, ok := msg.(llm.AssistantMessage); ok {
			return m.Stats.TotalTokens
		}
	}
	return 0
}
