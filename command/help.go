package command

import (
	"fmt"
	"unicode/utf8"

	"github.com/jjmrocha/go-algo/fn"
)

// Registry is what /help needs. *chat.Chat implements it.
type Registry interface {
	// Commands returns every registered command, sorted by name.
	Commands() []Command
}

type helpCmd struct{ reg Registry }

// Help returns the /help command, which lists the commands in reg. chat.New
// registers it.
func Help(reg Registry) Command {
	return helpCmd{reg: reg}
}

func (helpCmd) Name() string {
	return "help"
}

func (helpCmd) Help() string {
	return "Show this message"
}

func (c helpCmd) Run(ctx Context, _ string) error {
	ctx.Info(helpText(c.reg.Commands()))
	return nil
}

func helpText(cmds []Command) string {
	width := fn.Fold(cmds, 0, func(width int, cmd Command) int {
		return max(width, utf8.RuneCountInString(usageOf(cmd)))
	})

	return listText("Commands", fn.Map(cmds, func(cmd Command) string {
		return fmt.Sprintf("%-*s %s", width, usageOf(cmd), cmd.Help())
	}))
}

func usageOf(cmd Command) string {
	usage := "/" + cmd.Name()
	if a, ok := cmd.(Argumented); ok && a.Args() != "" {
		usage += " " + a.Args()
	}
	return usage
}
