package archive

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mholt/archives"
)

type Manager struct{}

func New() *Manager {
	return &Manager{}
}

func (m *Manager) Extract(ctx context.Context, archivePath, destDir string) error {
	archivePath = filepath.Clean(archivePath)
	destDir = filepath.Clean(destDir)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	format, stream, err := archives.Identify(ctx, archivePath, f)
	if err != nil {
		return fmt.Errorf("identify archive: %w", err)
	}

	ex, ok := format.(archives.Extractor)
	if !ok {
		return fmt.Errorf("unsupported archive format: %T", format)
	}

	return ex.Extract(ctx, stream, func(ctx context.Context, f archives.FileInfo) error {
		nameInArchive := f.NameInArchive
		targetPath := filepath.Join(destDir, filepath.Clean("/"+nameInArchive))

		if !strings.HasPrefix(targetPath, destDir+string(filepath.Separator)) && targetPath != destDir {
			return fmt.Errorf("path traversal blocked: %s", nameInArchive)
		}

		if f.IsDir() {
			return os.MkdirAll(targetPath, 0755)
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}

		out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}
		defer out.Close()

		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		_, err = io.Copy(out, rc)
		return err
	})
}

func (m *Manager) Archive(ctx context.Context, srcPaths []string, destArchive string) error {
	destArchive = filepath.Clean(destArchive)

	out, err := os.Create(destArchive)
	if err != nil {
		return err
	}
	defer out.Close()

	filesMap := make(map[string]string)
	for _, p := range srcPaths {
		p = filepath.Clean(p)
		filesMap[p] = ""
	}

	files, err := archives.FilesFromDisk(ctx, nil, filesMap)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(destArchive))
	var format archives.Archival

	switch ext {
	case ".zip":
		format = archives.Zip{}
	case ".tar":
		format = archives.Tar{}
	default:
		return fmt.Errorf("unsupported archive extension: %s (use .zip or .tar)", ext)
	}

	return format.Archive(ctx, out, files)
}
