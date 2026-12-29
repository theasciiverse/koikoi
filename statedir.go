//go:build !js

package main

import (
	"os"
	"path/filepath"
	"runtime"
)

// DefaultBaseDir is where the settings and the saved game live:
// $XDG_STATE_HOME/koikoi, or without that variable ~/.local/state/koikoi on
// Linux and macOS and %LOCALAPPDATA%\koikoi on Windows.
func DefaultBaseDir() string {
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) {
		dir = ""
	}
	if dir == "" && runtime.GOOS == "windows" {
		dir = os.Getenv("LOCALAPPDATA")
	}
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "koikoi")
}
