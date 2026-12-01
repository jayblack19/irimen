//go:build !windows

package main

import (
	"errors"
	"os/exec"
)

// Non-Windows builds exist only for development and testing.

const isWindows = false

func hideWindow(cmd *exec.Cmd) {}

func openPath(p string) { exec.Command("xdg-open", p).Start() }

func selectInExplorer(p string) { openPath(p) }

func pickVideo(title, startDir string) (string, error) {
	return "", errors.New("výběr souboru funguje jen ve Windows, napiš cestu ručně")
}

func killChildrenWithApp() {}
