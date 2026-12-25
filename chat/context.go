package chat

import (
	"context"

	"github.com/jjmrocha/ai-chat/command"
)

var (
	_ command.Context = commandContext{}
	_ command.Quitter = commandContext{}
)

type commandContext struct {
	c   *Chat
	ctx context.Context
}

func (cc commandContext) Info(text string) { cc.c.append(Info, text) }

func (cc commandContext) Clear() error { return cc.c.clear() }

func (cc commandContext) Context() context.Context { return cc.ctx }

func (cc commandContext) Quit() { cc.c.quit() }

func (cc commandContext) Compact() error {
	compacted, err := cc.c.agent.CompactContext(cc.ctx)
	if err == nil && !compacted {
		cc.Info("Nothing to compact.")
	}
	return err
}

func (c *Chat) clear() error {
	if err := c.agent.ResetSession(); err != nil {
		return err
	}
	c.mutate(func() {
		c.transcript = nil
		c.epoch++
		c.lastTokens = 0
	})
	return nil
}
