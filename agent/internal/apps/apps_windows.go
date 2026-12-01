//go:build windows

package apps

import (
	"os"
	"os/exec"
	"path/filepath"
)

func platformScan() []entry {
	return collect([]string{
		filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs`),
		filepath.Join(os.Getenv("AppData"), `Microsoft\Windows\Start Menu\Programs`),
	}, ".lnk", 3)
}

func platformOpen(path string) error {
	return exec.Command("cmd", "/C", "start", "", path).Run()
}
