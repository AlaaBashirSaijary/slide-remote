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
