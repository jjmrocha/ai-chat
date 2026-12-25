package ui

import (
	"math"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"

	"github.com/jjmrocha/ai-chat/chat"
)

const (
	maxInputLines = 6

	inputIndent = "  "
)

type model struct {
	core     chatCore
	styles   styles
	input    textarea.Model
	spinner  spinner.Model
	renderer *glamour.TermRenderer
	width    int
	ready    bool

	cursor   chat.Cursor
	printing bool
	stopping bool
	quitting bool
	spinning bool

	history   history
	completer completer
}

func newModel(core chatCore) model {
	return model{
		core:      core,
		styles:    newStyles(),
		input:     newInput(),
		spinner:   newSpinner(),
		renderer:  newRenderer(0),
		completer: newCompleter(core.Commands()),
	}
}

func newInput() textarea.Model {
	ti := textarea.New()
	ti.ShowLineNumbers = false
	ti.DynamicHeight = true
	ti.MinHeight = 1
	ti.MaxHeight = maxInputLines
	// Without this, the textarea accepts at most MaxHeight lines.
	ti.MaxContentHeight = math.MaxInt

	ti.KeyMap.InsertNewline = key.NewBinding(
		key.WithKeys("shift+enter", "alt+enter", "ctrl+j"),
		key.WithHelp("shift+enter", "insert newline"),
	)
	ti.Prompt = inputIndent
	ti.SetStyles(inputStyles())
	ti.Focus()
	return ti
}

func newSpinner() spinner.Model {
	sp := spinner.New(spinner.WithSpinner(spinner.Dot))
	sp.Style = fg(infoColor)
	return sp
}

func newRenderer(width int) *glamour.TermRenderer {
	r, _ := glamour.NewTermRenderer(
		glamour.WithStyles(markdownStyle()),
		glamour.WithChromaFormatter("terminal16"),
		glamour.WithWordWrap(width),
	)
	return r
}

func (m model) Init() tea.Cmd { return textarea.Blink }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	tick := m.startSpinner()

	next, cmd := m.update(msg)
	if tick == nil {
		return next, cmd
	}
	return next, tea.Batch(cmd, tick)
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.setWidth(msg.Width)
		return m.emit()

	case refreshMsg:
		return m.emit()

	case printedMsg:
		m.printing = false
		return m.emit()

	case quitMsg:
		m.stopping = true
		return m.emit()

	case spinner.TickMsg:
		return m, m.spin(msg)

	case tea.KeyPressMsg:
		if cmd, handled := m.handleKey(msg); handled {
			return m, cmd
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.completer.update(m.input.Value())
	return m, cmd
}

func (m *model) setWidth(width int) {
	if width != m.width {
		m.renderer = newRenderer(width)
	}
	m.width = width
	m.input.SetWidth(max(width-2, 0))
	m.ready = true
}

func (m model) busy() bool { return m.core.Progress().Stage != chat.Idle }

func (m *model) spin(tick spinner.TickMsg) tea.Cmd {
	if !m.busy() {
		m.spinning = false
		return nil
	}
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(tick)
	return cmd
}

func (m *model) handleKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.completer.open() && m.handleCompletionKey(msg) {
		return nil, true
	}
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return tea.Quit, true
	case "esc":
		if m.busy() {
			m.core.Cancel()
		}
		return nil, true
	case "enter":
		m.submit(m.input.Value())
		return nil, true
	case "up":
		return nil, m.recallOlder()
	case "down":
		return nil, m.recallNewer()
	}
	return nil, false
}

func (m *model) submit(text string) {
	m.setInput("")
	m.history.add(text)
	m.core.Submit(text)
}

func (m *model) setInput(text string) {
	m.input.SetValue(text)
	m.input.CursorEnd()
	m.completer.update(text)
}

func (m *model) startSpinner() tea.Cmd {
	if m.spinning || !m.busy() {
		return nil
	}
	m.spinning = true
	return m.spinner.Tick
}
