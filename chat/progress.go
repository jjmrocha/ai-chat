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

	// RunningTool means that the agent is running one or more tools.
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

	// Detail is the tool call for [RunningTool], and the typed input for
	// [RunningCommand]. If several tool calls are running, it is the oldest one.
	// It is empty for the other stages.
	Detail string

	// ToolCalls is the number of running tool calls. It is at least 1 for
	// [RunningTool] and zero for the other stages.
	ToolCalls int

	// Elapsed is the time since the stage started. For [RunningTool], it is the
	// time since the tool call in Detail started. It is zero for [Idle] and
	// [Cancelling].
	Elapsed time.Duration

	// Queued reports whether more input is waiting.
	Queued bool
}

// Progress returns what the Chat is doing now. It never waits for the agent.
func (c *Chat) Progress() Progress {
	c.mu.Lock()
	defer c.mu.Unlock()

	busy, queued, cancelling := c.inbox.state()
	p := Progress{Queued: queued}
	switch {
	case cancelling:
		p.Stage = Cancelling
	case len(c.runningTools) > 0:
		oldest := c.runningTools[0]
		p.Stage, p.Detail, p.Elapsed = RunningTool, oldest.text, c.now().Sub(oldest.start)
		p.ToolCalls = len(c.runningTools)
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
