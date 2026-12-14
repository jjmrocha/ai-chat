package chat

import (
	"fmt"
	"strings"

	"github.com/jjmrocha/ai-toolkit/llm"
)

// StatusInfo is the input of a [StatusFormatter]. Tokens counts the prompt and
// the reply of the last model request. ContextPercent is the percentage of the
// context window that they use, or zero when the window size is unknown.
type StatusInfo struct {
	Model          string
	Provider       llm.Provider
	Effort         llm.Effort
	ContextPercent float64
	Tokens         int
}

// StatusFormatter returns the text of the status line. See [WithStatusFormatter].
type StatusFormatter func(StatusInfo) string

// StatusText returns the status line: by default the model, the effort, the
// context use and the token count. It never waits for the agent, even while
// /model runs.
func (c *Chat) StatusText() string { return c.statusFmt(c.status()) }

func (c *Chat) status() StatusInfo {
	c.mu.Lock()
	mi, effort, tokens := c.modelInfo, c.effort, c.lastTokens
	c.mu.Unlock()

	info := StatusInfo{
		Model:    mi.Name,
		Provider: mi.Provider,
		Effort:   effort,
		Tokens:   tokens,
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
	return strings.Join(parts, " · ")
}
