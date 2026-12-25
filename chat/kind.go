package chat

// Kind says what a transcript [Line] is, so the front-end can style it.
type Kind int

// The kinds of [Line].
const (
	// User is input from the user.
	User Kind = iota

	// Reply is text from the agent, in Markdown.
	Reply

	// Info is command output or a notice, such as "Cancelled.".
	Info

	// Error is a failed turn, command or context compaction.
	Error

	// Activity is a tool call, with its result in [Line].Detail.
	Activity

	// Telemetry is the summary after a turn: its tool calls and times, and the
	// tokens of its final reply.
	Telemetry
)
