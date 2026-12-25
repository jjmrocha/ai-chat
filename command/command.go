package command

import "context"

// Context is what a running command can do to the chat.
type Context interface {
	// Info adds text to the transcript. To report a failure, return an error
	// from [Command].Run instead.
	Info(text string)

	// Clear starts a new conversation and empties the transcript.
	Clear() error

	// Compact summarizes the older turns. The transcript shows when it is done, or
	// that there was nothing to summarize. When it fails or the command is
	// cancelled, the conversation does not change and Compact returns the error.
	// Return that error from [Command].Run, because nothing else reports it.
	Compact() error

	// Context is cancelled when the user cancels the command or the chat closes.
	// Pass it to everything that the command waits for.
	Context() context.Context
}

// Command is a slash command. Commands run one at a time, so Run needs no
// locking, but a slow Run delays the input queued behind it.
type Command interface {
	// Name is the command word without the slash, such as "model".
	Name() string

	// Help is the description in /help, without the name of the command.
	Help() string

	// Run executes the command. args is the trimmed text after the command word.
	// If it returns an error, the transcript shows the error, or "Cancelled." when
	// the command was cancelled.
	Run(ctx Context, args string) error
}

// Argumented is an optional interface for a [Command] that takes arguments.
// Implement Args on the type that you register: if Args has a pointer receiver
// and you register a value, /help does not show the arguments.
type Argumented interface {
	// Args describes the arguments in /help, such as "[on|off] [name]".
	Args() string
}
