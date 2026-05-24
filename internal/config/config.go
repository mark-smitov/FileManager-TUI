package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	StartPath string
}

func Load() (*Config, error) {
	startPath, err := os.Getwd()
	if err != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			startPath = "."
		} else {
			startPath = home
		}
	}
	startPath = filepath.Clean(startPath)
	return &Config{StartPath: startPath}, nil
}
