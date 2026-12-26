// Package ui is the terminal front-end for a chat.Chat, built on Bubble Tea.
//
// [Run] shows the chat until the user quits. [StartWaiting] shows a spinner and a
// message while your program starts, before Run.
//
// Only the last few rows of the terminal are redrawn. Finished lines are printed
// like the output of any other program, so the user can select, copy and scroll
// them as usual. They keep their width when the window is resized.
//
// Keys:
//
//   - Enter sends the input.
//   - Shift+Enter, Alt+Enter or Ctrl+J adds a line.
//   - Up and Down show the previous or next input, from the first or last row of
//     the input.
//   - Esc stops the running turn or command and discards the queued input.
//   - Ctrl+C quits.
//
// A "/" at the start of the input opens a list of the matching commands. While it
// is open, Up and Down select a command, Enter runs it, Tab fills it in and Esc
// closes the list.
//
// The colors come from the terminal's theme. They cannot be configured.
package ui
