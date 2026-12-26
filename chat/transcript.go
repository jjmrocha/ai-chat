package chat

import (
	"slices"
	"strings"
)

// Line is one entry in the transcript. For an [Activity] line, Detail is a short
// form of the tool result and the time that the call took. For the other kinds,
// it is empty.
type Line struct {
	Kind   Kind
	Text   string
	Detail string
}

// Cursor is a position in the transcript. Get one from [Chat.Next], or start with
// the zero value.
type Cursor struct {
	placed bool
	n      int
}

// Next returns the lines added since cur, and the cursor for the next call. The
// zero Cursor starts at the first line after the last /clear. A cursor from before
// /clear still gets the lines that it has not read.
func (c *Chat) Next(cur Cursor) ([]Line, Cursor) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !cur.placed || cur.n > len(c.transcript) {
		cur.n = c.start
	}
	lines := slices.Clone(c.transcript[cur.n:])
	return lines, Cursor{placed: true, n: len(c.transcript)}
}

func (c *Chat) appendReply(content string) {
	text := sanitize(content)
	if strings.TrimSpace(text) == "" {
		return
	}

	c.append(Reply, text)
}

func (c *Chat) append(k Kind, text string) {
	c.appendLine(Line{Kind: k, Text: text})
}

func (c *Chat) appendLine(ln Line) {
	ln.Text = sanitize(ln.Text)
	ln.Detail = sanitize(ln.Detail)
	c.mutate(func() { c.transcript = append(c.transcript, ln) })
}
