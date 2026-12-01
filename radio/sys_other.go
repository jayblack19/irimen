//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"strings"
)

// Non-Windows builds exist only for development and testing.

const isWindows = false

func hideWindow(cmd *exec.Cmd) {}

func openPath(p string) { exec.Command("xdg-open", p).Start() }

func preventSleep() {}
func allowSleep()   {}

func protect(s string) (string, error) { return "plain:" + s, nil }

func unprotect(s string) (string, error) {
	if !strings.HasPrefix(s, "plain:") {
		return "", errors.New("neznámý formát klíče")
	}
	return strings.TrimPrefix(s, "plain:"), nil
}

func pick(kind, title string) (string, error) {
	return "", errors.New("výběr složky funguje jen ve Windows, napiš cestu ručně")
}
func killChildrenWithApp()    {}
func killStaleFFmpeg()        {}
func adoptSandboxData(string) {}
