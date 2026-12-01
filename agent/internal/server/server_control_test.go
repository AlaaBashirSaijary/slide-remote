package server

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/keys"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

type fakeLauncher struct {
	apps     []protocol.App
	launched []string
	err      error
}

func (f *fakeLauncher) List() ([]protocol.App, error) { return f.apps, nil }
func (f *fakeLauncher) Launch(id string) error {
	if f.err != nil {
		return f.err
	}
	f.launched = append(f.launched, id)
	return nil
}

func setupApps(t *testing.T, l *fakeLauncher) (*keys.Fake, string) {
	t.Helper()
	k := &keys.Fake{}
	opts := []Option{}
	if l != nil {
		opts = append(opts, WithLauncher(l))
	}
	ts := httptest.NewServer(New(k, tok, opts...).Handler())
	t.Cleanup(ts.Close)
	return k, "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
}

func TestNewActionsAreSent(t *testing.T) {
	k, url := setupApps(t, nil)
	c := hello(t, url)
	for _, a := range []string{"first", "close", "switchapp", "volup", "scrolldown"} {
		if r := rt(t, c, `{"t":"key","k":"`+a+`"}`); r != `{"t":"ok"}` {
			t.Fatalf("%s: %s", a, r)
		}
	}
	if k.Count() != 5 {
		t.Fatalf("sent %d", k.Count())
	}
}

func TestGotoTypesDigitsAndEnter(t *testing.T) {
	k, url := setupApps(t, nil)
	c := hello(t, url)
	if r := rt(t, c, `{"t":"goto","n":12}`); r != `{"t":"ok"}` {
		t.Fatal(r)
	}
	want := []protocol.Action{protocol.DigitAction(1), protocol.DigitAction(2), protocol.ActionEnter}
	if len(k.Sent) != 3 || k.Sent[0] != want[0] || k.Sent[1] != want[1] || k.Sent[2] != want[2] {
		t.Fatalf("sent %v", k.Sent)
	}
}

func TestGotoRequiresHello(t *testing.T) {
	k, url := setupApps(t, nil)
	c := dial(t, url)
	if r := rt(t, c, `{"t":"goto","n":3}`); !strings.Contains(r, `"err"`) || k.Count() != 0 {
		t.Fatalf("got %s sent %d", r, k.Count())
	}
}

func TestAppsListReturned(t *testing.T) {
	_, url := setupApps(t, &fakeLauncher{apps: []protocol.App{{ID: "a1", Name: "Keynote"}}})
	c := hello(t, url)
	r := rt(t, c, `{"t":"apps"}`)
	if !strings.Contains(r, `"t":"apps"`) || !strings.Contains(r, `"Keynote"`) {
		t.Fatal(r)
	}
}

func TestLaunchCallsLauncher(t *testing.T) {
	l := &fakeLauncher{}
	_, url := setupApps(t, l)
	c := hello(t, url)
	if r := rt(t, c, `{"t":"launch","id":"a1"}`); r != `{"t":"ok"}` {
		t.Fatal(r)
	}
	if len(l.launched) != 1 || l.launched[0] != "a1" {
		t.Fatalf("launched %v", l.launched)
	}
}

func TestLaunchErrorReturned(t *testing.T) {
	_, url := setupApps(t, &fakeLauncher{err: errors.New("unknown app")})
	c := hello(t, url)
	if r := rt(t, c, `{"t":"launch","id":"zz"}`); !strings.Contains(r, "unknown app") {
		t.Fatal(r)
	}
}

func TestLaunchRequiresHello(t *testing.T) {
	l := &fakeLauncher{}
	_, url := setupApps(t, l)
	c := dial(t, url)
	if r := rt(t, c, `{"t":"launch","id":"a1"}`); !strings.Contains(r, `"err"`) || len(l.launched) != 0 {
		t.Fatalf("got %s launched %v", r, l.launched)
	}
}

func TestAppsWithoutLauncherIsError(t *testing.T) {
	_, url := setupApps(t, nil)
	c := hello(t, url)
	if r := rt(t, c, `{"t":"apps"}`); !strings.Contains(r, "not available") {
		t.Fatal(r)
	}
}

func TestLaunchIsRateLimited(t *testing.T) {
	l := &fakeLauncher{}
	_, url := setupApps(t, l)
	c := hello(t, url)
	for i := 0; i < 10; i++ {
		rt(t, c, `{"t":"launch","id":"a1"}`)
	}
	if n := len(l.launched); n == 0 || n >= 10 {
		t.Fatalf("launched %d", n)
	}
}
