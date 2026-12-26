package command

import (
	"context"
	"slices"

	"github.com/jjmrocha/ai-toolkit/llm"
)

// ModelSwitcher is what /model needs. *agent.Agent implements it.
type ModelSwitcher interface {
	// ChangeModel switches to the named model and returns its details. If it fails,
	// the current model stays.
	ChangeModel(ctx context.Context, model string) (*llm.ModelInfo, error)
}

type modelCmd struct {
	models    ModelSwitcher
	available []string
}

// Model returns the /model command. Without an argument, it lists the available
// models. With one, it switches to that model, or fails with
// [llm.ErrModelNotFound] if the model is not in available.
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
