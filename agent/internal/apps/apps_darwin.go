//go:build darwin

package apps

import (
	"os"
	"os/exec"
	"path/filepath"
)

func platformScan() []entry {
	home, _ := os.UserHomeDir()
	return collect([]string{
		"/Applications",
		"/System/Applications",
		filepath.Join(home, "Applications"),
	}, ".app", 2)
}

func platformOpen(path string) error { return exec.Command("open", path).Run() }
