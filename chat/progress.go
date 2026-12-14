package chat

import "time"

// Stage is what a [Chat] is doing.
type Stage int

// The stages of a [Progress].
const (
	// Idle means that nothing is running.
	Idle Stage = iota

	// Thinking means that a turn is waiting for the model.
	Thinking

	// RunningTool means that the agent is running a tool.
	RunningTool

	// RunningCommand means that a slash command is running.
	RunningCommand

	// Cancelling means that the running turn or command was cancelled but has not
	// stopped yet.
	Cancelling
)

// Progress is a snapshot of what a [Chat] is doing. The zero value means idle.
type Progress struct {
	Stage Stage

	// Detail is the tool call for [RunningTool] and the typed input for
	// [RunningCommand]. It is empty for the other stages.
	Detail string

	// Elapsed is the time since the current stage started. It is zero for [Idle]
	// and [Cancelling].
	Elapsed time.Duration

	// Queued reports whether more input is waiting.
	Queued bool

	// Subagent describes the running sub-agent's work, such as
	// "3 tools · 12.30K tokens". It is empty when no sub-agent is running.
	Subagent string
}

// Progress returns what the Chat is doing now. It never waits for the agent.
func (c *Chat) Progress() Progress {
	c.mu.Lock()
	defer c.mu.Unlock()

	busy, queued, cancelling := c.inbox.state()
	p := Progress{Queued: queued, Subagent: c.subagent.text()}
	switch {
	case cancelling:
		p.Stage = Cancelling
	case c.pendingTool != "":
		p.Stage, p.Detail, p.Elapsed = RunningTool, c.pendingTool, c.stageElapsed()
	case c.pendingCommand != "":
		p.Stage, p.Detail, p.Elapsed = RunningCommand, c.pendingCommand, c.stageElapsed()
	case busy:
		p.Stage, p.Elapsed = Thinking, c.stageElapsed()
	}
	return p
}

func (c *Chat) stageElapsed() time.Duration {
	if c.stageStart.IsZero() {
		return 0
	}
	return c.now().Sub(c.stageStart)
}
