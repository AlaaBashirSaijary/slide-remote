package protocol

import (
	"strings"
	"testing"
)

func TestParseHello(t *testing.T) {
	m, err := Parse([]byte(`{"t":"hello","token":"abc"}`))
	if err != nil || m.Type != "hello" || m.Token != "abc" {
		t.Fatalf("got %+v, %v", m, err)
	}
}

func TestParseKeyNext(t *testing.T) {
	m, err := Parse([]byte(`{"t":"key","k":"next"}`))
	if err != nil || m.Action != ActionNext {
		t.Fatalf("got %+v, %v", m, err)
	}
}

func TestParseUnknownAction(t *testing.T) {
	if _, err := Parse([]byte(`{"t":"key","k":"explode"}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseMalformedJSON(t *testing.T) {
	if _, err := Parse([]byte(`{nope`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseOversized(t *testing.T) {
	big := `{"t":"hello","token":"` + strings.Repeat("a", 1100) + `"}`
	if len(big) <= 1024 {
		t.Fatal("test bug")
	}
	if _, err := Parse([]byte(big)); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseTap(t *testing.T) {
	m, err := Parse([]byte(`{"t":"tap","x":0,"y":1}`))
	if err != nil || m.X == nil || *m.X != 0 || *m.Y != 1 {
		t.Fatalf("got %+v, %v", m, err)
	}
}

func TestParseTapInvalid(t *testing.T) {
	for _, in := range []string{`{"t":"tap"}`, `{"t":"tap","x":0.5}`, `{"t":"tap","x":1.5,"y":0.5}`, `{"t":"tap","x":-0.1,"y":0.5}`} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("expected error for %s", in)
		}
	}
}

func TestParseMirror(t *testing.T) {
	m, err := Parse([]byte(`{"t":"mirror","on":false}`))
	if err != nil || m.On == nil || *m.On {
		t.Fatalf("got %+v, %v", m, err)
	}
	if _, err := Parse([]byte(`{"t":"mirror"}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseNewActions(t *testing.T) {
	for _, a := range []string{"first", "last", "close", "switchapp", "desktop", "volup", "voldown", "mute", "playpause", "scrollup", "scrolldown"} {
		if _, err := Parse([]byte(`{"t":"key","k":"` + a + `"}`)); err != nil {
			t.Errorf("%s: %v", a, err)
		}
	}
}

func TestParseRejectsInternalActions(t *testing.T) {
	for _, a := range []string{"digit1", "enter"} {
		if _, err := Parse([]byte(`{"t":"key","k":"` + a + `"}`)); err == nil {
			t.Errorf("%s must not be accepted from the phone", a)
		}
	}
}

func TestParseGoto(t *testing.T) {
	m, err := Parse([]byte(`{"t":"goto","n":12}`))
	if err != nil || m.N == nil || *m.N != 12 {
		t.Fatalf("got %+v, %v", m, err)
	}
	for _, in := range []string{`{"t":"goto"}`, `{"t":"goto","n":0}`, `{"t":"goto","n":10000}`} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("expected error for %s", in)
		}
	}
}

func TestParseAppsAndLaunch(t *testing.T) {
	if _, err := Parse([]byte(`{"t":"apps"}`)); err != nil {
		t.Fatal(err)
	}
	if m, err := Parse([]byte(`{"t":"launch","id":"abc"}`)); err != nil || m.ID != "abc" {
		t.Fatalf("got %+v %v", m, err)
	}
	if _, err := Parse([]byte(`{"t":"launch"}`)); err == nil {
		t.Fatal("expected error")
	}
}
