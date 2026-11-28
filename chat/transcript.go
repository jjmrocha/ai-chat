package chat

import "slices"

// Line is one entry in the transcript: the text to show and the [Kind]
// a front-end styles it by. Text carries no decoration — no prompt glyph, no
// bullet, no indent — so a renderer is free to present it however it likes.
//
// Detail is the second half of a paired entry and is empty for most kinds. For
// [Activity] it holds the tool result belonging to the call in Text, so
// a renderer can style request and response differently without parsing.
type Line struct {
	Kind   Kind
	Text   string
	Detail string
}

// Cursor marks how much of the transcript a front-end has already shown. The
// zero value is the start of the transcript; pass each Cursor [Chat.Next]
// returns back to the following call.
type Cursor struct {
	epoch uint64
	n     int
}

// Next returns a copy of the lines added since cur, and the cursor to pass next
// time. If /clear reset the transcript after cur was taken, it returns
// the new transcript from its first line, so a front-end printing incrementally
// never skips or repeats a line.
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
