// Package apps lists programs installed on the laptop and opens them.
// Only programs found by the agent's own scan can be launched: the phone
// sends an id from that list, never a command or a path.
package apps

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

type Launcher interface {
	List() ([]protocol.App, error)
	Launch(id string) error
}

type entry struct{ path, name string }

func idFor(path string) string {
	h := sha1.Sum([]byte(path))
	return hex.EncodeToString(h[:6])
}

// collect finds entries below roots. For ".app" the entries are directories
// (macOS bundles, not descended into); otherwise they are files with suffix.
func collect(roots []string, suffix string, maxDepth int) []entry {
	var out []entry
	for _, root := range roots {
		root = filepath.Clean(root)
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // unreadable or missing: skip
			}
			rel, _ := filepath.Rel(root, p)
			depth := 0
			if rel != "." {
				depth = strings.Count(rel, string(filepath.Separator)) + 1
			}
			if d.IsDir() && depth >= maxDepth && !strings.HasSuffix(d.Name(), suffix) {
				return filepath.SkipDir
			}
			if !strings.HasSuffix(d.Name(), suffix) || d.IsDir() != (suffix == ".app") {
				return nil
			}
			name := strings.TrimSuffix(d.Name(), suffix)
			if strings.Contains(strings.ToLower(name), "uninstall") {
				return nil
			}
			out = append(out, entry{p, name})
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		})
	}
	return out
}

// parseDesktop reads a Linux .desktop file: its name, and whether to show it.
func parseDesktop(b []byte) (string, bool) {
	var name string
	var isApp, hidden bool
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok {
			continue
		}
		switch k {
		case "Type":
			isApp = v == "Application"
		case "Name":
			if name == "" {
				name = v
			}
		case "NoDisplay", "Hidden":
			if v == "true" {
				hidden = true
			}
		}
	}
	return name, isApp && !hidden && name != ""
}

// Catalog scans, remembers what it found, and opens only those programs.
type Catalog struct {
	scan func() []entry
	open func(path string) error

	mu    sync.Mutex
	paths map[string]string
}

func newCatalog(scan func() []entry, open func(string) error) *Catalog {
	return &Catalog{scan: scan, open: open, paths: map[string]string{}}
}

// New returns the catalog for this operating system.
func New() *Catalog { return newCatalog(platformScan, platformOpen) }

func (c *Catalog) refresh() []protocol.App {
	seen := map[string]bool{}
	paths := map[string]string{}
	var list []protocol.App
	for _, e := range c.scan() {
		key := strings.ToLower(e.name)
		if seen[key] {
			continue
		}
		seen[key] = true
		id := idFor(e.path)
		paths[id] = e.path
		list = append(list, protocol.App{ID: id, Name: e.name})
	}
	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	c.mu.Lock()
	c.paths = paths
	c.mu.Unlock()
	return list
}

func (c *Catalog) List() ([]protocol.App, error) { return c.refresh(), nil }

func (c *Catalog) Launch(id string) error {
	c.mu.Lock()
	empty := len(c.paths) == 0
	c.mu.Unlock()
	if empty {
		c.refresh()
	}
	c.mu.Lock()
	path, ok := c.paths[id]
	c.mu.Unlock()
	if !ok {
		return errors.New("unknown app")
	}
	return c.open(path)
}
