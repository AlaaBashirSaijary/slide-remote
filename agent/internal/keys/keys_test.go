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

func TestComboForNewActions(t *testing.T) {
	cases := map[protocol.Action]Combo{
		protocol.ActionFirst:      {Key: "Home"},
		protocol.ActionLast:       {Key: "End"},
		protocol.ActionClose:      {Mods: ModPrimary, Key: "w"},
		protocol.ActionSwitchApp:  {Mods: ModSwitch, Key: "Tab"},
		protocol.ActionDesktop:    {Mods: ModSuper, Key: "d"},
		protocol.ActionVolUp:      {Key: "VolUp"},
		protocol.ActionVolDown:    {Key: "VolDown"},
		protocol.ActionMute:       {Key: "Mute"},
		protocol.ActionPlayPause:  {Key: "Space"},
		protocol.ActionScrollUp:   {Key: "Page_Up"},
		protocol.ActionScrollDown: {Key: "Page_Down"},
		protocol.ActionEnter:      {Key: "Return"},
		protocol.DigitAction(7):   {Key: "7"},
	}
	for a, want := range cases {
		got, ok := ComboFor(a)
		if !ok || got != want {
			t.Errorf("%s: got %+v,%v want %+v", a, got, ok, want)
		}
	}
	if _, ok := ComboFor("nope"); ok {
		t.Error("unknown action should not map")
	}
}

func TestGotoSequence(t *testing.T) {
	got := GotoActions(142)
	want := []protocol.Action{protocol.DigitAction(1), protocol.DigitAction(4), protocol.DigitAction(2), protocol.ActionEnter}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}
