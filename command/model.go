package command

import (
	"context"
	"slices"

	"github.com/jjmrocha/ai-toolkit/llm"
)

// ModelSwitcher is what /model needs. *agent.Agent implements it.
type ModelSwitcher interface {
	// ChangeModel switches to the named model and returns its details. After an
	// error, the current model stays.
	ChangeModel(ctx context.Context, model string) (*llm.ModelInfo, error)
}

type modelCmd struct {
	models    ModelSwitcher
	available []string
}

// Model returns the /model command. Without an argument it lists available; with
// one it switches to that model. A model that is not in available fails with
// [llm.ErrModelNotFound].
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

func (m modelCmd) Run(ctx Context, args string) error {
	if args == "" {
		printList(ctx, "Models", "No models available.", m.available)
		return nil
	}
	if !slices.Contains(m.available, args) {
		return llm.ErrModelNotFound
	}
	if _, err := m.models.ChangeModel(ctx.Context(), args); err != nil {
		return err
	}
	ctx.Info("Switched to: " + args)
	return nil
}
