package app

import "context"

type Navigator interface {
	ReadDir(path string) ([]FileInfo, error)
}

type FileSystemOps interface {
	Copy(src, dst string) error
	Move(src, dst string) error
	Delete(path string) error
	Exists(path string) bool
}

type Clipboard interface {
	Copy(paths []string)
	Cut(paths []string)
	Paste(dstDir string, fsOps FileSystemOps) error
	IsCut() bool
	Clear()
}

type Archiver interface {
	Extract(ctx context.Context, archivePath, destDir string) error
	Archive(ctx context.Context, srcPaths []string, destArchive string) error
}

type Styler interface {
	HeaderText(text string, width int) string
	FileLine(name string, isDir, selected, cursor bool, width int) string
	StatusBar(text string, width int) string
	Error(text string) string
	Info(text string) string
	Help(width int) string
}
