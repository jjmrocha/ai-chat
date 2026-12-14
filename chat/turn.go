package chat

import "context"

func (c *Chat) turn(ctx context.Context, text string) {
	c.append(User, text)

	resp, err := c.agent.Process(ctx, text)
	if err != nil {
		c.reportFailure(ctx, err)
		return
	}

	c.append(Reply, resp.Content)
	if line := c.telemetryFmt(resp.Metadata); line != "" {
		c.append(Telemetry, line)
	}
}

func (c *Chat) reportFailure(ctx context.Context, err error) {
	if cancelledByUser(ctx) {
		c.append(Info, "Cancelled.")
		return
	}
	c.append(Error, "Error: "+err.Error())
}
