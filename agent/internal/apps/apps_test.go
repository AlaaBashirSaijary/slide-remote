package apps

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func mk(t *testing.T, root string, isDir bool, rel string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if isDir {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func names(es []entry) map[string]bool {
	m := map[string]bool{}
	for _, e := range es {
		m[e.name] = true
	}
	return m
}

func TestCollectAppBundles(t *testing.T) {
	root := t.TempDir()
	mk(t, root, true, "Keynote.app/Contents")
	mk(t, root, true, "Safari.app")
	mk(t, root, true, "Utilities/Terminal.app")
	mk(t, root, false, "readme.txt")
	got := names(collect([]string{root}, ".app", 2))
	if !got["Keynote"] || !got["Safari"] || !got["Terminal"] || len(got) != 3 {
		t.Fatalf("got %v", got)
	}
}

func TestCollectFilesAndFilters(t *testing.T) {
	root := t.TempDir()
	mk(t, root, false, "PowerPoint.lnk")
	mk(t, root, false, "Office/Word.lnk")
	mk(t, root, false, "Uninstall Foo.lnk")
	mk(t, root, false, "notes.txt")
	got := names(collect([]string{root, filepath.Join(root, "missing")}, ".lnk", 3))
	if !got["PowerPoint"] || !got["Word"] || got["Uninstall Foo"] || len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}

func TestParseDesktop(t *testing.T) {
	name, ok := parseDesktop([]byte("[Desktop Entry]\nType=Application\nName=Impress\nName[ar]=x\nExec=soffice\n"))
	if !ok || name != "Impress" {
		t.Fatalf("got %q %v", name, ok)
	}
	if _, ok := parseDesktop([]byte("[Desktop Entry]\nType=Application\nName=Hidden\nNoDisplay=true\n")); ok {
		t.Fatal("NoDisplay entries must be skipped")
	}
	if _, ok := parseDesktop([]byte("[Desktop Entry]\nType=Link\nName=Web\n")); ok {
		t.Fatal("only Type=Application")
	}
	if _, ok := parseDesktop([]byte("[Desktop Entry]\nType=Application\n")); ok {
		t.Fatal("name required")
	}
}

func fakeCatalog(opened *[]string) *Catalog {
	return newCatalog(
		func() []entry {
			return []entry{{"/a/Zed.app", "Zed"}, {"/a/alpha.app", "alpha"}, {"/b/Zed.app", "Zed"}}
		},
		func(p string) error { *opened = append(*opened, p); return nil },
	)
}

func TestListSortedAndDeduped(t *testing.T) {
	var opened []string
	list, err := fakeCatalog(&opened).List()
	if err != nil || len(list) != 2 || list[0].Name != "alpha" || list[1].Name != "Zed" {
		t.Fatalf("got %v %v", list, err)
	}
}

func TestLaunchOnlyListedApps(t *testing.T) {
	var opened []string
	c := fakeCatalog(&opened)
	list, _ := c.List()
	if err := c.Launch("deadbeef"); err == nil || len(opened) != 0 {
		t.Fatalf("unknown id must fail, opened %v err %v", opened, err)
	}
	if err := c.Launch(list[0].ID); err != nil || len(opened) != 1 || opened[0] != "/a/alpha.app" {
		t.Fatalf("opened %v err %v", opened, err)
	}
}

func TestLaunchScansWhenNeverListed(t *testing.T) {
	var opened []string
	c := fakeCatalog(&opened)
	id := idFor("/a/alpha.app")
	if err := c.Launch(id); err != nil || len(opened) != 1 {
		t.Fatalf("opened %v err %v", opened, err)
	}
}

func TestLaunchErrorPropagates(t *testing.T) {
	c := newCatalog(func() []entry { return []entry{{"/a/X.app", "X"}} }, func(string) error { return errors.New("boom") })
	if err := c.Launch(idFor("/a/X.app")); err == nil {
		t.Fatal("expected error")
	}
}
