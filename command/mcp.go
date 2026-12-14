package command

import (
	"context"
	"errors"
	"time"

	"github.com/jjmrocha/ai-chat/internal/text"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/go-algo/fn"
)

// MCPController is what /mcp needs. *mcp.Manager implements it.
type MCPController interface {
	// Status returns every registered server and whether it is running.
	Status() []mcp.Status

	// Start starts the named server.
	Start(ctx context.Context, name string) error

	// Stop stops the named server.
	Stop(name string) error
}

const mcpStartTimeout = 2 * time.Minute

type mcpCmd struct{ mgr MCPController }

// MCP returns the /mcp command, which lists the servers of mgr, or starts or stops
// one of them. The name is optional when there is only one server. Starting a
// server fails if it takes more than two minutes.
func MCP(mgr MCPController) Command {
	return mcpCmd{mgr: mgr}
}

func (mcpCmd) Name() string {
	return "mcp"
}

func (mcpCmd) Help() string {
	return "Show or toggle MCP servers"
}

func (mcpCmd) Args() string {
	return "[on|off] [name]"
}

func (c mcpCmd) Run(ctx Context, args string) error {
	action, name := text.CutWord(args)

	switch action {
	case "":
		c.list(ctx)
		return nil
	case "on", "off":
		return c.toggle(ctx, action, name)
	default:
		return errors.New("usage: /mcp " + c.Args())
	}
}

func (c mcpCmd) list(ctx Context) {
	items := fn.Map(c.mgr.Status(), func(s mcp.Status) string {
		state := "off"
		if s.Active {
			state = "on"
		}
		return s.Name + ": " + state
	})
	printList(ctx, "MCP servers", "No MCP servers registered.", items)
}

func (c mcpCmd) toggle(ctx Context, action, name string) error {
	target, ok := c.resolveName(name)
	if !ok {
		return errors.New("specify an MCP name: /mcp " + action + " <name>")
	}

	verb, err := c.switchServer(ctx.Context(), action == "on", target)
	if err != nil {
		return err
	}
	ctx.Info("MCP " + target + " " + verb + ".")
	return nil
}

func (c mcpCmd) switchServer(ctx context.Context, on bool, name string) (verb string, err error) {
	if on {
		ctx, cancel := context.WithTimeout(ctx, mcpStartTimeout)
		defer cancel()
		return "started", c.mgr.Start(ctx, name)
	}
	return "stopped", c.mgr.Stop(name)
}

func (c mcpCmd) resolveName(name string) (string, bool) {
	if name != "" {
		return name, true
	}
	if statuses := c.mgr.Status(); len(statuses) == 1 {
		return statuses[0].Name, true
	}
	return "", false
}
