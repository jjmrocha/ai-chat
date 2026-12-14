package chat

import "slices"

// Line is one entry in the transcript. Detail is the tool result of an [Activity]
// line and is empty for the other kinds.
type Line struct {
	Kind   Kind
	Text   string
	Detail string
}

// Cursor is a position in the transcript. The zero value is the start.
type Cursor struct {
	epoch uint64
	n     int
}

// Next returns the lines added since cur, and the cursor for the next call. After
// /clear, it starts again from the first line of the new transcript.
func (c *Chat) Next(cur Cursor) ([]Line, Cursor) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cur.epoch != c.epoch || cur.n > len(c.transcript) {
		cur = Cursor{epoch: c.epoch}
	}
	lines := slices.Clone(c.transcript[cur.n:])
	return lines, Cursor{epoch: c.epoch, n: len(c.transcript)}
}

func (c *Chat) append(k Kind, text string) {
	c.appendLine(Line{Kind: k, Text: text})
}

func (c *Chat) appendLine(ln Line) {
	ln.Text = sanitize(ln.Text)
	ln.Detail = sanitize(ln.Detail)
	c.mutate(func() { c.transcript = append(c.transcript, ln) })
}
