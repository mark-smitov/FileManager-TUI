package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"go-tui-fm/internal/app"
	"go-tui-fm/internal/config"
	"go-tui-fm/internal/core/archive"
	"go-tui-fm/internal/core/clipboard"
	"go-tui-fm/internal/core/filesystem"
	"go-tui-fm/internal/core/navigator"
	"go-tui-fm/internal/ui/styles"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	nav := navigator.New()
	fsOps := filesystem.New()
	clip := clipboard.New()
	arch := archive.New()
	styler := styles.New()

	m := app.NewModel(cfg.StartPath, nav, fsOps, clip, arch, styler)

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
