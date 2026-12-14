package ui

import (
	"charm.land/bubbles/v2/textarea"
	"charm.land/lipgloss/v2"
)

type styles struct {
	headerName lipgloss.Style
	user       lipgloss.Style
	info       lipgloss.Style
	err        lipgloss.Style
	activity   lipgloss.Style
	telemetry  lipgloss.Style
	turnSep    lipgloss.Style
	footer     lipgloss.Style
	completion lipgloss.Style
	selected   lipgloss.Style
}

func fg(color string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color))
}

func newStyles() styles {
	return styles{
		headerName: fg(accentColor).Bold(true),
		user:       fg(accentColor).Bold(true),
		info:       fg(infoColor),
		err:        fg(errorColor),
		activity:   lipgloss.NewStyle().Italic(true),
		telemetry:  lipgloss.NewStyle().Italic(true),
		turnSep:    fg(mutedColor),
		footer:     lipgloss.NewStyle().Italic(true),
		completion: lipgloss.NewStyle(),
		selected:   fg(infoColor).Bold(true),
	}
}

func inputStyles() textarea.Styles {
	s := textarea.DefaultDarkStyles()
	for _, state := range []*textarea.StyleState{&s.Focused, &s.Blurred} {
		state.Base = lipgloss.NewStyle()
		state.CursorLine = lipgloss.NewStyle()
		state.Prompt = lipgloss.NewStyle()
		state.Text = lipgloss.NewStyle()
		state.Placeholder = fg(mutedColor)
	}
	s.Cursor.Color = lipgloss.Color(infoColor)
	return s
}
