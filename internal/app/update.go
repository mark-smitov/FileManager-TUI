package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type loadDirMsg struct {
	path    string
	entries []FileInfo
	err     error
}

func (m Model) loadDirCmd(path string) tea.Cmd {
	return func() tea.Msg {
		entries, err := m.Nav.ReadDir(path)
		return loadDirMsg{path: path, entries: entries, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.Mode {
		case ModeConfirm:
			return m.handleConfirm(msg)
		case ModeInput:
			return m.handleInput(msg)
		default:
			return m.handleNormal(msg)
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case loadDirMsg:
		if msg.err != nil {
			m.Err = msg.err.Error()
			m.Message = ""
		} else {
			m.CurrentPath = msg.path
			m.Entries = msg.entries
			m.Cursor = 0
			m.Selected = make(map[int]bool)
			m.Message = fmt.Sprintf("Загружено: %s", msg.path)
			m.Err = ""
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.Cursor > 0 {
			m.Cursor--
		}

	case "down", "j":
		if m.Cursor < len(m.Entries)-1 {
			m.Cursor++
		}

	case "enter", "l", "right":
		if len(m.Entries) == 0 {
			return m, nil
		}
		selected := m.Entries[m.Cursor]
		if selected.IsDir {
			newPath := filepath.Join(m.CurrentPath, selected.Name)
			return m, m.loadDirCmd(newPath)
		}
		if m.isArchive(selected.Name) {
			m.Message = "Нажмите 'u' для распаковки"
		}

	case "backspace", "h", "left":
		parent := filepath.Dir(m.CurrentPath)
		if parent != m.CurrentPath {
			return m, m.loadDirCmd(parent)
		}

	case " ":
		if len(m.Entries) > 0 {
			if _, ok := m.Selected[m.Cursor]; ok {
				delete(m.Selected, m.Cursor)
			} else {
				m.Selected[m.Cursor] = true
			}
		}

	case "c":
		paths := m.getSelectedPaths()
		if len(paths) > 0 {
			m.Clip.Copy(paths)
			m.Message = fmt.Sprintf("Скопировано: %d", len(paths))
		}

	case "x":
		paths := m.getSelectedPaths()
		if len(paths) > 0 {
			m.Clip.Cut(paths)
			m.Message = fmt.Sprintf("Вырезано: %d", len(paths))
		}

	case "v":
		if err := m.Clip.Paste(m.CurrentPath, m.Fs); err != nil {
			m.Err = err.Error()
		} else {
			m.Message = "Вставлено"
			return m, m.loadDirCmd(m.CurrentPath)
		}

	case "d":
		if len(m.getSelectedPaths()) > 0 {
			m.Mode = ModeConfirm
			m.Confirm = ConfirmDelete
			m.Message = "Удалить выбранное? (y/n)"
		}

	case "a":
		paths := m.getSelectedPaths()
		if len(paths) > 0 {
			m.Mode = ModeInput
			m.InputValue = "архив.zip"
			m.Message = "Archive name: " + m.InputValue
		}

	case "u":
		if len(m.Entries) > 0 {
			selected := m.Entries[m.Cursor]
			if m.isArchive(selected.Name) {
				archivePath := filepath.Join(m.CurrentPath, selected.Name)
				destDir := filepath.Join(m.CurrentPath, strings.TrimSuffix(selected.Name, filepath.Ext(selected.Name)))
				ctx := context.Background()
				if err := m.Arch.Extract(ctx, archivePath, destDir); err != nil {
					m.Err = err.Error()
				} else {
					m.Message = fmt.Sprintf("Распаковано в %s", destDir)
					return m, m.loadDirCmd(m.CurrentPath)
				}
			}
		}
	}

	return m, nil
}

func (m Model) handleConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		if m.Confirm == ConfirmDelete {
			paths := m.getSelectedPaths()
			for _, p := range paths {
				if err := m.Fs.Delete(p); err != nil {
					m.Err = err.Error()
					m.Mode = ModeNormal
					return m, nil
				}
			}
			m.Message = "Удалено"
			m.Mode = ModeNormal
			return m, m.loadDirCmd(m.CurrentPath)
		}
	case "n", "esc", "q":
		m.Mode = ModeNormal
		m.Message = "Отменено"
	}
	return m, nil
}

func (m Model) handleInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		paths := m.getSelectedPaths()
		dest := filepath.Join(m.CurrentPath, m.InputValue)
		ctx := context.Background()
		if err := m.Arch.Archive(ctx, paths, dest); err != nil {
			m.Err = err.Error()
		} else {
			m.Message = fmt.Sprintf("Заархивировано в %s", dest)
		}
		m.Mode = ModeNormal
		m.InputValue = ""
		return m, m.loadDirCmd(m.CurrentPath)

	case "esc":
		m.Mode = ModeNormal
		m.InputValue = ""
		m.Message = "Отменено"

	case "backspace":
		if len(m.InputValue) > 0 {
			m.InputValue = m.InputValue[:len(m.InputValue)-1]
			m.Message = "Имя архива: " + m.InputValue
		}

	default:
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 0 {
			m.InputValue += string(msg.Runes)
			m.Message = "Имя архива: " + m.InputValue
		}
	}
	return m, nil
}

func (m Model) getSelectedPaths() []string {
	var paths []string
	if len(m.Selected) == 0 && len(m.Entries) > 0 {
		paths = append(paths, filepath.Join(m.CurrentPath, m.Entries[m.Cursor].Name))
	} else {
		for idx := range m.Selected {
			if idx < len(m.Entries) {
				paths = append(paths, filepath.Join(m.CurrentPath, m.Entries[idx].Name))
			}
		}
	}
	return paths
}

func (m Model) isArchive(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".rar":
		return true
	}
	return false
}
