package server

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/keys"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/screen"
	"nhooyr.io/websocket"
)

func setupScreen(t *testing.T, sc screen.Screen) string {
	t.Helper()
	ts := httptest.NewServer(New(&keys.Fake{}, tok, WithScreen(sc), WithFrameInterval(10*time.Millisecond)).Handler())
	t.Cleanup(ts.Close)
	return "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
}

func TestTapClicksAtPosition(t *testing.T) {
	f := &screen.Fake{}
	c := hello(t, setupScreen(t, f))
	if r := rt(t, c, `{"t":"tap","x":0.25,"y":0.75}`); r != `{"t":"ok"}` {
		t.Fatal(r)
	}
	if f.ClickCount() != 1 || f.Clicks[0] != [2]float64{0.25, 0.75} {
		t.Fatalf("clicks %v", f.Clicks)
	}
}

func TestTapRequiresHello(t *testing.T) {
	f := &screen.Fake{}
	c := dial(t, setupScreen(t, f))
	if r := rt(t, c, `{"t":"tap","x":0.5,"y":0.5}`); !strings.Contains(r, `"err"`) || f.ClickCount() != 0 {
		t.Fatalf("got %s clicks %d", r, f.ClickCount())
	}
}

func TestTapOutOfRangeRejected(t *testing.T) {
	f := &screen.Fake{}
	c := hello(t, setupScreen(t, f))
	if r := rt(t, c, `{"t":"tap","x":2,"y":0.5}`); !strings.Contains(r, `"err"`) || f.ClickCount() != 0 {
		t.Fatalf("got %s", r)
	}
}

func TestTapWithoutScreenIsError(t *testing.T) {
	_, url := setup(t)
	c := hello(t, url)
	if r := rt(t, c, `{"t":"tap","x":0.5,"y":0.5}`); !strings.Contains(r, "not available") {
		t.Fatal(r)
	}
}

func TestMirrorSendsJPEGFrames(t *testing.T) {
	c := hello(t, setupScreen(t, &screen.Fake{}))
	if r := rt(t, c, `{"t":"mirror","on":true}`); r != `{"t":"ok"}` {
		t.Fatal(r)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	typ, b, err := c.Read(ctx)
	if err != nil || typ != websocket.MessageBinary || len(b) < 3 || b[0] != 0xFF || b[1] != 0xD8 {
		t.Fatalf("type %v err %v head % x", typ, err, b[:min(3, len(b))])
	}
}

func TestMirrorCaptureErrorReported(t *testing.T) {
	c := hello(t, setupScreen(t, &screen.Fake{Err: errBoom{}}))
	rt(t, c, `{"t":"mirror","on":true}`)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, b, err := c.Read(ctx)
	if err != nil || !strings.Contains(string(b), "boom") {
		t.Fatalf("got %s %v", b, err)
	}
}

type errBoom struct{}

func (errBoom) Error() string { return "boom" }

func TestMirrorRequiresHello(t *testing.T) {
	c := dial(t, setupScreen(t, &screen.Fake{}))
	if r := rt(t, c, `{"t":"mirror","on":true}`); !strings.Contains(r, `"err"`) {
		t.Fatal(r)
	}
}
