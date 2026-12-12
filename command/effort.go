package command

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/fn"
)

// EffortSwitcher is what /effort drives. *agent.Agent satisfies it.
type EffortSwitcher interface {
	// ChangeEffort switches the reasoning effort, returning an error for an
	// unsupported level.
	ChangeEffort(e llm.Effort) error
	// ModelInfo returns the details of the current model. Its
	// ReasoningRequired capability takes [llm.EffortOff] out of the levels.
	ModelInfo() *llm.ModelInfo
}

type effortCmd struct{ effort EffortSwitcher }

// Effort returns the /effort command: with no argument it lists the reasoning
// effort levels the current model accepts, otherwise it switches effort to the
// named one. A model that cannot stop reasoning does not accept
// [llm.EffortOff].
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

var effortLevels = []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}

func (c effortCmd) Run(ctx Context, args string) {
	if args == "" {
		ctx.Info(listText("Effort levels", c.levels()))
		return
	}
	effort := llm.Effort(args)
	if !c.accepts(effort) || c.effort.ChangeEffort(effort) != nil {
		ctx.Error("Effort must be: " + strings.Join(c.levels(), ", "))
		return
	}
	ctx.Info("Effort: " + args)
}

func (c effortCmd) levels() []string {
	return fn.Map(fn.Filter(effortLevels, c.accepts), func(e llm.Effort) string { return string(e) })
}

func (c effortCmd) accepts(e llm.Effort) bool {
	return e != llm.EffortOff || !c.effort.ModelInfo().Capabilities.ReasoningRequired
}
