// Package chat is the core of a terminal chat agent. A [Chat] sends input to an
// ai-toolkit agent and keeps the transcript of the conversation.
//
// This package does not draw anything. It stores text in [Line] values and tells
// an [Observer] when to redraw. Package ui is the terminal front-end. A script or
// a test can use a Chat without a front-end.
package chat
