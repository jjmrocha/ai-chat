package command

type compactCmd struct{}

// Compact returns the /compact command, which summarizes the older turns.
func Compact() Command {
	return compactCmd{}
}

func (compactCmd) Name() string {
	return "compact"
}

func (compactCmd) Help() string {
	return "Force context compaction"
}

func (compactCmd) Run(ctx Context, _ string) error {
	return ctx.Compact()
}
