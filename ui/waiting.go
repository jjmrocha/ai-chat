package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

type (
	waitingTextMsg    string
	waitingPrintMsg   string
	waitingPrintedMsg struct{}
	waitingStopMsg    struct{}
)

// Waiting is a spinner with a message. Create it with [StartWaiting].
type Waiting struct {
	program *tea.Program
	out     io.Writer
	done    chan struct{}

	mu      sync.Mutex
	stopped bool
}

// StartWaiting shows a spinner and text on one line, and returns at once. text
// must be one line without control characters, because it is drawn as given. Text
// wider than the terminal is cut.
//
// Call [Waiting.Stop] before you print anything else or call [Run]. Cancelling ctx
// also stops the spinner. While it is visible, key presses are discarded, but
// Ctrl+C erases the line and then interrupts the process as usual.
//
// When standard output is not a terminal, nothing is drawn and only
// [Waiting.Println] has an effect.
func StartWaiting(ctx context.Context, text string) *Waiting {
	fd := os.Stdout.Fd()
	if !term.IsTerminal(fd) {
		return &Waiting{out: os.Stdout}
	}

	width, _, _ := term.GetSize(fd)
	return startWaiting(ctx, text, os.Stdout, width, interruptProcess)
}

func startWaiting(ctx context.Context, text string, out io.Writer, width int, interrupt func(), opts ...tea.ProgramOption) *Waiting {
	opts = append(opts, tea.WithOutput(out), tea.WithoutSignalHandler())
	p := tea.NewProgram(newWaitingModel(text, width), opts...)
	w := &Waiting{program: p, out: out, done: make(chan struct{})}
	go func() {
		final, _ := p.Run()
		close(w.done)
		if m, ok := final.(waitingModel); ok && m.interrupted {
			interrupt()
		}
	}()
	go w.stopOn(ctx)
	return w
}

func interruptProcess() {
	if p, err := os.FindProcess(os.Getpid()); err == nil {
		_ = p.Signal(os.Interrupt)
	}
}

func (w *Waiting) stopOn(ctx context.Context) {
	select {
	case <-ctx.Done():
		w.Stop()
	case <-w.done:
	}
}

// SetText replaces the message. It does nothing after [Waiting.Stop].
func (w *Waiting) SetText(text string) {
	if w.program == nil {
		return
	}
	w.program.Send(waitingTextMsg(text))
}

// Println prints text above the spinner, where it stays. If there is no spinner,
// for example after [Waiting.Stop], it writes text to standard output. Empty text
// prints nothing.
func (w *Waiting) Println(text string) {
	if text == "" {
		return
	}
	if w.printAboveSpinner(text) {
		return
	}

	if w.program != nil {
		<-w.done
	}
	_, _ = fmt.Fprintln(w.out, text)
}

func (w *Waiting) printAboveSpinner(text string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.program == nil || w.stopped || w.ended() {
		return false
	}
	w.program.Send(waitingPrintMsg(text))
	return true
}

func (w *Waiting) ended() bool {
	select {
	case <-w.done:
		return true
	default:
		return false
	}
}

// Stop erases the spinner and the message, and returns when they are gone. You can
// call it more than once.
func (w *Waiting) Stop() {
	if w.program == nil {
		return
	}

	w.mu.Lock()
	w.stopped = true
	w.mu.Unlock()

	w.program.Send(waitingStopMsg{})
	<-w.done
}

type waitingModel struct {
	spinner spinner.Model
	style   lipgloss.Style
	text    string
	width   int

	queue    []string
	printing bool
	stopping bool

	stopped     bool
	interrupted bool
}

func newWaitingModel(text string, width int) waitingModel {
	return waitingModel{
		spinner: newSpinner(),
		style:   newStyles().footer,
		text:    text,
		width:   width,
	}
}

func (m waitingModel) Init() tea.Cmd { return m.spinner.Tick }

func (m waitingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case waitingTextMsg:
		m.text = string(msg)
	case waitingPrintMsg:
		m.queue = append(m.queue, string(msg))
		return m.flush()
	case waitingPrintedMsg:
		m.printing = false
		return m.flush()
	case waitingStopMsg:
		m.stopping = true
		return m.flush()
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.stopped, m.interrupted = true, true
			return m, tea.Quit
		}
	case spinner.TickMsg:
		var tick tea.Cmd
		m.spinner, tick = m.spinner.Update(msg)
		return m, tick
	}
	return m, nil
}

func (m waitingModel) flush() (tea.Model, tea.Cmd) {
	if m.printing {
		return m, nil
	}
	if len(m.queue) > 0 {
		cmd := printLines(m.queue, waitingPrintedMsg{})
		m.queue, m.printing = nil, true
		return m, cmd
	}
	if m.stopping {
		m.stopped = true
		return m, tea.Quit
	}
	return m, nil
}

func (m waitingModel) View() tea.View {
	if m.stopped {
		return tea.NewView("")
	}
	line := m.spinner.View() + m.style.Render(" "+m.text)
	return tea.NewView(ansi.Truncate(line, m.width, "…"))
}
