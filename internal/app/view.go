package app

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	if m.Width == 0 || m.Height == 0 {
		return "Загрузка..."
	}

	var b strings.Builder

	header := m.Styles.HeaderText(m.CurrentPath, m.Width)
	b.WriteString(header + "\n")

	listHeight := m.Height - 4
	start := 0
	end := len(m.Entries)

	if m.Cursor >= listHeight {
		start = m.Cursor - listHeight + 1
		end = start + listHeight
		if end > len(m.Entries) {
			end = len(m.Entries)
			start = end - listHeight
			if start < 0 {
				start = 0
			}
		}
	}
	if end > start+listHeight {
		end = start + listHeight
	}

	for i := start; i < end && i < len(m.Entries); i++ {
		e := m.Entries[i]
		selected := m.Selected[i]
		cursor := i == m.Cursor
		line := m.Styles.FileLine(e.Name, e.IsDir, selected, cursor, m.Width)
		b.WriteString(line + "\n")
	}

	for i := 0; i < listHeight-(end-start); i++ {
		b.WriteString(strings.Repeat(" ", m.Width) + "\n")
	}

	var status string
	if m.Err != "" {
		status = m.Styles.Error(m.Err)
	} else if m.Message != "" {
		status = m.Styles.Info(m.Message)
	} else {
		if len(m.Entries) > 0 && m.Cursor < len(m.Entries) {
			e := m.Entries[m.Cursor]
			text := fmt.Sprintf("%s | Размер: %d | %s", e.Mode, e.Size, e.ModTime)
			status = m.Styles.StatusBar(text, m.Width)
		} else {
			status = m.Styles.StatusBar("Пусто", m.Width)
		}
	}
	b.WriteString(status + "\n")

	help := m.Styles.Help(m.Width)
	b.WriteString(help)

	return b.String()
}
