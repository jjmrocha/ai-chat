package chat

import (
	"fmt"
	"strings"

	"github.com/jjmrocha/ai-toolkit/llm"
)

// StatusInfo is the input of a [StatusFormatter].
type StatusInfo struct {
	Model    string
	Provider llm.Provider
	Effort   llm.Effort

	// ContextPercent is the percentage of the context window that Tokens fills. It
	// is zero when the size of the window is unknown.
	ContextPercent float64

	// Tokens counts the prompt and the reply of the last model request. After
	// /clear or a context compaction, it is zero until the next reply.
	Tokens int

	// Subagents describes the running sub-agents, for example
	// "sub-agents: 2 (90.12K tokens)", or "sub-agents: 0" when none is running. The
	// token count is the sum of the last model request of each one. Subagents is
	// empty without [WithSubagents].
	Subagents string
}

// StatusFormatter returns the text of the status line. See [WithStatusFormatter].
type StatusFormatter func(StatusInfo) string

// StatusText returns the status line. By default, it shows the model, the context
// use and the token count. It also shows the effort if it is not off, and the
// running sub-agents if you use [WithSubagents]. StatusText never waits for the
// agent, even while /model runs.
func (c *Chat) StatusText() string { return c.statusFmt(c.status()) }

func (c *Chat) status() StatusInfo {
	c.mu.Lock()
	mi, effort, tokens := c.modelInfo, c.effort, c.lastTokens
	subagents := c.subagents.text()
	c.mu.Unlock()

	info := StatusInfo{
		Model:     mi.Name,
		Provider:  mi.Provider,
		Effort:    effort,
		Tokens:    tokens,
		Subagents: subagents,
	}
	if mi.ContextSize > 0 {
		info.ContextPercent = float64(tokens) * 100 / float64(mi.ContextSize)
	}
	return info
}

func (c *Chat) refreshModel() {
	info, effort := *c.agent.ModelInfo(), c.agent.Effort()
	info.Name = sanitize(info.Name)
	c.mutate(func() { c.modelInfo, c.effort = info, effort })
}

func defaultStatusFormatter(info StatusInfo) string {
	name := info.Model
	if name == "" {
		name = "—"
	}
	if info.Provider != "" {
		name = fmt.Sprintf("%s (%s)", name, info.Provider)
	}
	parts := []string{name}
	if info.Effort != llm.EffortOff && info.Effort != "" {
		parts = append(parts, string(info.Effort))
	}
	parts = append(parts, fmt.Sprintf("ctx: %.0f%%", info.ContextPercent))
	parts = append(parts, fmt.Sprintf("tokens: %s", formatTokens(info.Tokens)))
	if info.Subagents != "" {
		parts = append(parts, info.Subagents)
	}
	return strings.Join(parts, " · ")
}
