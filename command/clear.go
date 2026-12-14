package command

type clearCmd struct{}

// Clear returns the /clear command, which starts a new conversation. Lines that
// the terminal already shows stay there.
func Clear() Command {
	return clearCmd{}
}

func (clearCmd) Name() string {
	return "clear"
}

func (clearCmd) Help() string {
	return "Reset conversation"
}

func (clearCmd) Run(ctx Context, _ string) error {
	if err := ctx.Clear(); err != nil {
		return err
	}

	ctx.Info("Context cleared.")
	return nil
}
