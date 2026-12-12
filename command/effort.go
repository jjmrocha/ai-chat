package command

import (
	"slices"
	"strings"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/fn"
)

// EffortSwitcher is what /effort drives. *agent.Agent satisfies it.
type EffortSwitcher interface {
	// ChangeEffort switches the reasoning effort, returning an error for an
	// unsupported level.
	ChangeEffort(e llm.Effort) error
	// ModelInfo returns the details of the current model. Its capabilities give
	// the levels; see [llm.Capabilities.Efforts].
	ModelInfo() *llm.ModelInfo
}

type effortCmd struct{ effort EffortSwitcher }

// Effort returns the /effort command: with no argument it lists the reasoning
// effort levels the current model accepts, otherwise it switches effort to the
// named one. A level the model does not accept is rejected without calling
// effort.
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

func (c effortCmd) Run(ctx Context, args string) {
	levels := c.effort.ModelInfo().Capabilities.Efforts()
	names := fn.Map(levels, func(e llm.Effort) string { return string(e) })

	if args == "" {
		ctx.Info(listText("Effort levels", names))
		return
	}
	effort := llm.Effort(args)
	if !slices.Contains(levels, effort) || c.effort.ChangeEffort(effort) != nil {
		ctx.Error("Effort must be: " + strings.Join(names, ", "))
		return
	}
	ctx.Info("Effort: " + args)
}
