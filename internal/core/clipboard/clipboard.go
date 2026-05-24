package clipboard

import (
	"fmt"
	"path/filepath"

	"go-tui-fm/internal/app"
)

type Manager struct {
	paths []string
	isCut bool
}

func New() *Manager {
	return &Manager{}
}

func (m *Manager) Copy(paths []string) {
	m.paths = make([]string, len(paths))
	copy(m.paths, paths)
	m.isCut = false
}

func (m *Manager) Cut(paths []string) {
	m.paths = make([]string, len(paths))
	copy(m.paths, paths)
	m.isCut = true
}

func (m *Manager) Paste(dstDir string, fsOps app.FileSystemOps) error {
	if len(m.paths) == 0 {
		return fmt.Errorf("clipboard is empty")
	}

	for _, src := range m.paths {
		base := filepath.Base(src)
		dst := filepath.Join(dstDir, base)

		if fsOps.Exists(dst) {
			continue
		}

		if m.isCut {
			if err := fsOps.Move(src, dst); err != nil {
				return err
			}
		} else {
			if err := fsOps.Copy(src, dst); err != nil {
				return err
			}
		}
	}

	if m.isCut {
		m.Clear()
	}
	return nil
}

func (m *Manager) IsCut() bool {
	return m.isCut
}

func (m *Manager) Clear() {
	m.paths = nil
	m.isCut = false
}
