package styles

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type Styles struct {
	Header        lipgloss.Style
	Dir           lipgloss.Style
	File          lipgloss.Style
	Selected      lipgloss.Style
	StatusBarSty  lipgloss.Style
	ErrorSty      lipgloss.Style
	InfoSty       lipgloss.Style
	HelpSty       lipgloss.Style
	Cursor        lipgloss.Style
}

func New() *Styles {
	return &Styles{
		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#8B4513")).
			Padding(0, 1),

		Dir: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00BFFF")),

		File: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E0E0E0")),

		Selected: lipgloss.NewStyle().
			Background(lipgloss.Color("#3C3836")).
			Foreground(lipgloss.Color("#FABD2F")),

		Cursor: lipgloss.NewStyle().
			Background(lipgloss.Color("#504945")).
			Foreground(lipgloss.Color("#EBDBB2")),

		StatusBarSty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#333333")).
			Padding(0, 1),

		ErrorSty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555")).
			Bold(true),

		InfoSty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#50FA7B")),

		HelpSty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")),
	}
}

func (s *Styles) HeaderText(text string, width int) string {
	return s.Header.Width(width).Render(text)
}

func (s *Styles) FileLine(name string, isDir, selected, cursor bool, width int) string {
	var style lipgloss.Style
	switch {
	case cursor && selected:
		style = s.Selected.Copy().Inherit(s.Cursor)
	case cursor:
		style = s.Cursor
	case selected:
		style = s.Selected
	case isDir:
		style = s.Dir
	default:
		style = s.File
	}

	icon := "📄"
	if isDir {
		icon = "📁"
	}
	if selected {
		icon = "✓" + icon
	}

	line := fmt.Sprintf("%s %s", icon, name)
	return style.Width(width).Render(line)
}

func (s *Styles) StatusBar(text string, width int) string {
	return s.StatusBarSty.Width(width).Render(text)
}

func (s *Styles) Error(text string) string {
	return s.ErrorSty.Render(text)
}

func (s *Styles) Info(text string) string {
	return s.InfoSty.Render(text)
}

func (s *Styles) Help(width int) string {
	help := "↑↓/kj:нав | enter:откр | bksp/h:назад | space:выб | c:копир | x:вырез | v:встав | d:удал | a:архив | u:распак | q:вых"
	return s.HelpSty.Width(width).Render(help)
}
