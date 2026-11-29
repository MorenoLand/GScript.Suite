package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

func TestPlayThrow(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	a.togglePlay()
	h.frame()
	step := func(n int) {
		for range n {
			h.frame()
		}
	}
	a.playCarrying, a.playDir = "stone", 3
	a.throwPlayObject()
	step(6)
	if len(a.playThrows) != 1 || a.playCarrying != "" {
		t.Fatalf("throw %d %q", len(a.playThrows), a.playCarrying)
	}
	renderTo(t, a, "play-throw")
	step(32)
	if len(a.playThrows) != 0 || len(a.playLeaps) == 0 {
		t.Fatalf("landing %d %d", len(a.playThrows), len(a.playLeaps))
	}
	renderTo(t, a, "play-leaps")
	step(30)
	if len(a.playLeaps) != 0 {
		t.Fatalf("debris remains %d", len(a.playLeaps))
	}
}

func TestPlayNickname(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	a.togglePlay()
	h.frame()
	renderTo(t, a, "play-nick")
}

func TestPlayLinkKeepsCoordinate(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	a.togglePlay()
	h.frame()
	a.playX, a.playY = 200, 300
	a.triggerPlayLink(levelfmt.Object{Type: levelfmt.ObjLink, NextLevel: a.docs[0].Level.Name, NextX: "playerx", NextY: "5"})
	if a.playX != 200 || a.playY != 5*16+25 {
		t.Fatalf("arrived at %v %v", a.playX, a.playY)
	}
}
