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
