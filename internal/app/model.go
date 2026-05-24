package app

import (
	tea "github.com/charmbracelet/bubbletea"
)

type Mode int

const (
	ModeNormal Mode = iota
	ModeConfirm
	ModeInput
)

type ConfirmAction int

const (
	ConfirmNone ConfirmAction = iota
	ConfirmDelete
)

type Model struct {
	Width       int
	Height      int
	CurrentPath string
	Entries     []FileInfo
	Cursor      int
	Selected    map[int]bool
	Mode        Mode
	Confirm     ConfirmAction
	InputValue  string
	Message     string
	Err         string

	Nav    Navigator
	Fs     FileSystemOps
	Clip   Clipboard
	Arch   Archiver
	Styles Styler
}

type FileInfo struct {
	Name    string
	Size    int64
	ModTime string
	IsDir   bool
	Mode    string
}

func NewModel(startPath string, nav Navigator, fs FileSystemOps, clip Clipboard, arch Archiver, styler Styler) Model {
	return Model{
		CurrentPath: startPath,
		Selected:    make(map[int]bool),
		Mode:        ModeNormal,
		Nav:         nav,
		Fs:          fs,
		Clip:        clip,
		Arch:        arch,
		Styles:      styler,
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadDirCmd(m.CurrentPath)
}
