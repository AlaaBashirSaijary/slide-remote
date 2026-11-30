package keys

import (
	"errors"
	"testing"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

func TestKeyForMapping(t *testing.T) {
	want := map[protocol.Action]string{
		protocol.ActionNext:  "Right",
		protocol.ActionPrev:  "Left",
		protocol.ActionStart: "F5",
		protocol.ActionStop:  "Escape",
		protocol.ActionBlank: "b",
	}
	for a, n := range want {
		got, ok := KeyFor(a)
		if !ok || got != n {
			t.Errorf("%s: got %q,%v want %q", a, got, ok, n)
		}
	}
	if _, ok := KeyFor("nope"); ok {
		t.Error("unknown action should not map")
	}
}

func TestFakeRecords(t *testing.T) {
	f := &Fake{}
	_ = f.Send(protocol.ActionNext)
	if len(f.Sent) != 1 || f.Sent[0] != protocol.ActionNext {
		t.Fatalf("got %v", f.Sent)
	}
	f.Err = errors.New("boom")
	if err := f.Send(protocol.ActionPrev); err == nil {
		t.Fatal("expected error")
	}
	if len(f.Sent) != 1 {
		t.Fatal("failed send must not record")
	}
}
