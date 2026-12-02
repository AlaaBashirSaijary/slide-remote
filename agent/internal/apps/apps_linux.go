//go:build linux

package apps

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func platformScan() []entry {
	home, _ := os.UserHomeDir()
	var out []entry
	for _, e := range collect([]string{
		"/usr/share/applications",
		"/var/lib/flatpak/exports/share/applications",
		filepath.Join(home, ".local/share/applications"),
	}, ".desktop", 2) {
		b, err := os.ReadFile(e.path)
		if err != nil {
			continue
		}
		if name, ok := parseDesktop(b); ok {
			out = append(out, entry{e.path, name})
		}
	}
	return out
}

func platformOpen(path string) error {
	if err := exec.Command("gio", "launch", path).Run(); err == nil {
		return nil
	}
	return exec.Command("gtk-launch", strings.TrimSuffix(filepath.Base(path), ".desktop")).Run()
}
