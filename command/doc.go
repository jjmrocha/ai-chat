// Package command defines slash commands for a terminal chat agent and contains
// the built-in ones.
//
// To add a command, implement [Command] and register it with chat.WithCommand. A
// command reaches the chat only through its [Context]. Pass everything else that
// it needs when you create it, as [MCP] and [Skills] do.
package command
