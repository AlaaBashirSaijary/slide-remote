package server

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/keys"
	"nhooyr.io/websocket"
)

const tok = "tok123"

func setup(t *testing.T) (*keys.Fake, string) {
	t.Helper()
	f := &keys.Fake{}
	ts := httptest.NewServer(New(f, tok).Handler())
	t.Cleanup(ts.Close)
	return f, "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
}

func dial(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	ctx, c := context.WithTimeout(context.Background(), 3*time.Second)
	defer c()
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

func rt(t *testing.T, c *websocket.Conn, msg string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Write(ctx, websocket.MessageText, []byte(msg)); err != nil {
		return "WRITE_ERR"
	}
	_, b, err := c.Read(ctx)
	if err != nil {
		return "READ_ERR"
	}
	return string(b)
}

func hello(t *testing.T, url string) *websocket.Conn {
	c := dial(t, url)
	if r := rt(t, c, `{"t":"hello","token":"`+tok+`"}`); r != `{"t":"ok"}` {
		t.Fatalf("hello reply %s", r)
	}
	return c
}

func TestRejectsWrongToken(t *testing.T) {
	f, url := setup(t)
	c := dial(t, url)
	r := rt(t, c, `{"t":"hello","token":"bad"}`)
	if !strings.Contains(r, `"err"`) {
		t.Fatalf("got %s", r)
	}
	rt(t, c, `{"t":"key","k":"next"}`)
	if f.Count() != 0 {
		t.Fatal("key sent after bad token")
	}
}

func TestRejectsKeyBeforeHello(t *testing.T) {
	f, url := setup(t)
	c := dial(t, url)
	r := rt(t, c, `{"t":"key","k":"next"}`)
	if !strings.Contains(r, `"err"`) || f.Count() != 0 {
		t.Fatalf("got %s sent %d", r, f.Count())
	}
}

func TestKeyNextSendsOnce(t *testing.T) {
	f, url := setup(t)
	c := hello(t, url)
	if r := rt(t, c, `{"t":"key","k":"next"}`); r != `{"t":"ok"}` {
		t.Fatal(r)
	}
	if f.Count() != 1 {
		t.Fatalf("sent %d", f.Count())
	}
}

func TestReconnectSameTokenWorks(t *testing.T) {
	f, url := setup(t)
	c := hello(t, url)
	c.CloseNow()
	c2 := hello(t, url)
	if r := rt(t, c2, `{"t":"key","k":"prev"}`); r != `{"t":"ok"}` {
		t.Fatal(r)
	}
	if f.Count() != 1 {
		t.Fatal("not sent")
	}
}

func TestNewHelloReplacesOldConnection(t *testing.T) {
	_, url := setup(t)
	old := hello(t, url)
	hello(t, url)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, _, err := old.Read(ctx); err == nil {
		t.Fatal("old connection should be closed")
	}
}

func TestMalformedFrameKeepsServing(t *testing.T) {
	_, url := setup(t)
	c := hello(t, url)
	if r := rt(t, c, `{nope`); !strings.Contains(r, `"err"`) {
		t.Fatal(r)
	}
	if r := rt(t, c, `{"t":"key","k":"explode"}`); !strings.Contains(r, `"err"`) {
		t.Fatal(r)
	}
	if r := rt(t, c, `{"t":"key","k":"next"}`); r != `{"t":"ok"}` {
		t.Fatal(r)
	}
}

func TestSenderErrorReturnedAsErr(t *testing.T) {
	f, url := setup(t)
	c := hello(t, url)
	f.Err = errors.New("no accessibility")
	r := rt(t, c, `{"t":"key","k":"next"}`)
	if !strings.Contains(r, "no accessibility") {
		t.Fatal(r)
	}
}

func TestRateLimit(t *testing.T) {
	f, url := setup(t)
	c := hello(t, url)
	for i := 0; i < 50; i++ {
		rt(t, c, `{"t":"key","k":"next"}`)
	}
	if n := f.Count(); n >= 50 || n == 0 {
		t.Fatalf("sent %d", n)
	}
}
