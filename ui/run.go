package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-chat/command"
)

type chatCore interface {
	Name() string
	Next(cur chat.Cursor) ([]chat.Line, chat.Cursor)
	StatusText() string
	Progress() chat.Progress
	Submit(text string)
	Cancel()
	Commands() []command.Command
}

type (
	refreshMsg struct{}
	quitMsg    struct{}

	printedMsg struct{}
)

type observer struct{ program *tea.Program }

func (o *observer) Changed() { go o.program.Send(refreshMsg{}) }

func (o *observer) Quit() { go o.program.Send(quitMsg{}) }

// Run shows core in the terminal until the user quits or ctx is cancelled. It
// returns nil when the user quits, and an error when ctx is cancelled or the
// terminal fails.
//
// Run replaces the observer of core. Before it returns, it calls chat.Chat.Close,
// so the agent is idle afterwards.
func Run(ctx context.Context, core *chat.Chat) error {
	return run(ctx, core)
}

func run(ctx context.Context, core *chat.Chat, opts ...tea.ProgramOption) error {
	p := tea.NewProgram(newModel(core), append(opts, tea.WithContext(ctx))...)
	core.SetObserver(&observer{program: p})
	defer core.Close()
	_, err := p.Run()
	return err
}
