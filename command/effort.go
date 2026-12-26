package command

import (
	"errors"
	"slices"
	"strings"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/fn"
)

// EffortSwitcher is what /effort needs. *agent.Agent implements it.
type EffortSwitcher interface {
	// ChangeEffort switches to e. It returns an error if e is not a known effort.
	ChangeEffort(e llm.Effort) error
	// ModelInfo returns the current model, with the efforts it accepts.
	ModelInfo() *llm.ModelInfo
}

type effortCmd struct{ effort EffortSwitcher }

// Effort returns the /effort command. Without an argument, it lists the reasoning
// efforts that the current model accepts. With one, it switches to that effort.
func Effort(effort EffortSwitcher) Command {
	return effortCmd{effort: effort}
}

func (effortCmd) Name() string {
	return "effort"
}

func (effortCmd) Help() string {
	return "Show or switch reasoning effort"
}

func (effortCmd) Args() string {
	return "[level]"
}

func (c effortCmd) Run(ctx Context, args string) error {
	levels := c.effort.ModelInfo().Capabilities.Efforts
	names := fn.Map(levels, func(e llm.Effort) string { return string(e) })

	if args == "" {
		ctx.Info(listText("Effort levels", names))
		return nil
	}

	effort := llm.Effort(args)
	if !slices.Contains(levels, effort) {
		return errors.New("effort must be: " + strings.Join(names, ", "))
	}
	if err := c.effort.ChangeEffort(effort); err != nil {
		return err
	}
	ctx.Info("Effort: " + args)
	return nil
}
