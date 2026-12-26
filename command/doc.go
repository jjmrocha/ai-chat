// Package command defines the slash commands of a chat and contains the built-in
// ones.
//
// To add a command, implement [Command] and register it with chat.WithCommand. A
// command uses the chat only through its [Context]. If it needs anything else,
// pass that when you create the command, as [MCP] and [Skills] do.
package command
