// Package ui is the terminal front-end for a chat.Chat, built on Bubble Tea.
//
// [Run] shows the chat until the user quits. [StartWaiting] shows a spinner and a
// message before that, while a program starts.
//
// The UI uses a few rows at the bottom of the terminal. Finished lines go into the
// terminal's scrollback, so the user can select, copy and scroll them as usual.
// They are not drawn again, so they keep their width when the window is resized.
//
// Keys:
//
//   - Enter sends the input.
//   - Shift+Enter, Alt+Enter or Ctrl+J adds a line.
//   - Up and Down show earlier and later inputs.
//   - Esc stops the running turn or command and discards queued input.
//   - Ctrl+C quits.
//
// A "/" at the start of the input opens a list of commands. There, Up and Down
// select, Enter runs the selected command, Tab fills it in and Esc closes the
// list.
//
// All colors are ANSI color numbers, so the terminal's theme decides how they
// look. They cannot be configured.
package ui
