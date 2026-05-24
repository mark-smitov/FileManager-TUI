package navigator

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"go-tui-fm/internal/app"
)

type Navigator struct{}

func New() *Navigator {
	return &Navigator{}
}

func (n *Navigator) ReadDir(path string) ([]app.FileInfo, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("read dir %q: %w", path, err)
	}

	var infos []app.FileInfo
	absPath, _ := filepath.Abs(path)
	parent := filepath.Dir(absPath)
	if parent != absPath {
		infos = append(infos, app.FileInfo{
			Name:  "..",
			IsDir: true,
			Mode:  "drwxr-xr-x",
		})
	}

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		infos = append(infos, app.FileInfo{
			Name:    e.Name(),
			Size:    info.Size(),
			ModTime: info.ModTime().Format("2006-01-02 15:04"),
			IsDir:   e.IsDir(),
			Mode:    info.Mode().String(),
		})
	}

	sort.Slice(infos, func(i, j int) bool {
		if infos[i].IsDir != infos[j].IsDir {
			return infos[i].IsDir
		}
		return infos[i].Name < infos[j].Name
	})

	return infos, nil
}
