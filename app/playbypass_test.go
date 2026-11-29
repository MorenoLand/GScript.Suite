package app

import (
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestPlayEditBypass(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.frame()
	a.togglePlay()
	h.frame()
	press := func() {
		a.handleKey(key.Event{Name: "3", State: key.Press})
		for range 3 {
			h.now = h.now.Add(time.Second / 30)
			h.frame()
		}
	}
	press()
	ed := a.playingLevel
	if !a.playMode || !a.playBypass {
		t.Fatal("bypass not enabled")
	}
	if _, ok := ui.DebugRects()["level.controls"]; !ok {
		t.Fatal("editor controls hidden")
	}
	pan := ed.PanX
	a.keyRight = true
	for range 10 {
		h.now = h.now.Add(time.Second / 30)
		h.frame()
	}
	if ed.PanX != pan {
		t.Fatalf("editor pan not restored %d %d", pan, ed.PanX)
	}
	renderTo(t, a, "play-bypass")
	a.keyRight = false
	press()
	if a.playBypass {
		t.Fatal("bypass not disabled")
	}
}
