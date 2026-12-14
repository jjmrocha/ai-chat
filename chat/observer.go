package chat

// Observer receives signals from a [Chat]. Both methods can be called from any
// goroutine and must not block.
type Observer interface {
	// Changed reports a change in the transcript, the progress or the status
	// line.
	Changed()

	// Quit reports that the user ran /exit.
	Quit()
}

// SetObserver replaces the observer. A nil o removes it. ui.Run sets its own
// observer.
func (c *Chat) SetObserver(o Observer) {
	c.mu.Lock()
	c.observer = o
	c.mu.Unlock()
}

func (c *Chat) quit() {
	if o := c.currentObserver(); o != nil {
		o.Quit()
	}
}

func (c *Chat) notify() {
	if o := c.currentObserver(); o != nil {
		o.Changed()
	}
}

func (c *Chat) currentObserver() Observer {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.observer
}

func (c *Chat) mutate(change func()) {
	c.mu.Lock()
	change()
	c.mu.Unlock()
	c.notify()
}
