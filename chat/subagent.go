package chat

import (
	"maps"
	"strconv"

	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/go-algo/fn"
)

var _ subagent.Feedback = subagentFeedback{}

type subagentRuns map[string]int

func (r subagentRuns) text() string {
	if len(r) == 0 {
		return ""
	}

	text := "sub-agents: " + strconv.Itoa(len(r))
	if tokens := r.tokens(); tokens > 0 {
		text += " (" + formatTokens(tokens) + " tokens)"
	}

	return text
}

func (r subagentRuns) tokens() int {
	return fn.FoldSeq(maps.Values(r), 0, func(sum, tokens int) int { return sum + tokens })
}

type subagentFeedback struct{ c *Chat }

func (f subagentFeedback) SubagentStarted(sessionID, _ string) {
	f.c.mutate(func() { f.c.subagents[sessionID] = 0 })
}

func (f subagentFeedback) SubagentFinished(sessionID, _ string, _ error) {
	f.c.mutate(func() { delete(f.c.subagents, sessionID) })
}

func (f subagentFeedback) ToolCalled(_, _, _ string) {}

func (f subagentFeedback) TokensUsed(sessionID, _ string, totalTokens, _ int) {
	f.c.mutate(func() { f.c.subagents[sessionID] = totalTokens })
}
