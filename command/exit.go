package command

// Quitter is what /exit needs.
type Quitter interface {
	// Quit asks the front-end to stop.
	Quit()
}

type exitCmd struct{ q Quitter }

// Exit returns the /exit command. chat.New registers it.
func Exit(q Quitter) Command {
	return exitCmd{q: q}
}

func (exitCmd) Name() string {
	return "exit"
}

func (exitCmd) Help() string {
	return "Quit"
}

func (c exitCmd) Run(Context, string) error {
	c.q.Quit()
	return nil
}
