package command

import (
	"context"
	"slices"

	"github.com/jjmrocha/ai-toolkit/llm"
)

// ModelSwitcher is what /model drives. *agent.Agent satisfies it.
type ModelSwitcher interface {
	// ChangeModel switches to the named model and returns its details. It
	// returns an error on failure and keeps the current model.
	ChangeModel(ctx context.Context, model string) (*llm.ModelInfo, error)
}

type modelCmd struct {
	models    ModelSwitcher
	available []string
}

// Model returns the /model command: with no argument it lists available,
// otherwise it switches models to the named one. A name not in available is
// rejected with [llm.ErrModelNotFound], without calling models.
func Model(models ModelSwitcher, available []string) Command {
	return modelCmd{models: models, available: slices.Clone(available)}
}

func (modelCmd) Name() string {
	return "model"
}

func (modelCmd) Help() string {
	return "Show or switch model"
}

func (modelCmd) Args() string {
	return "[name]"
}

func (m modelCmd) Run(ctx Context, args string) {
	if args == "" {
		printList(ctx, "Models", "No models available.", m.available)
		return
	}
	if !slices.Contains(m.available, args) {
		printErr(ctx, llm.ErrModelNotFound)
		return
	}
	if _, err := m.models.ChangeModel(ctx.Context(), args); err != nil {
		printErr(ctx, err)
		return
	}
	ctx.Info("Switched to: " + args)
}
