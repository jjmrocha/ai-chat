package chat

// Kind is the type of a [Line]. The front-end uses it to style the line.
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

	// Activity is a finished tool call, with its result in [Line].Detail.
	Activity

	// Telemetry is the summary after a turn, from the [TelemetryFormatter].
	Telemetry
)
