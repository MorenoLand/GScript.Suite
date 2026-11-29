package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

func TestPlayPushAndPull(t *testing.T) {
	a := New(nil)
	ed := level.New()
	a.addLevelTab(ed)
	a.playX, a.playY, a.playDir = 320, 320, 2
	ed.Level.Objects = append(ed.Level.Objects, levelfmt.Object{Type: levelfmt.ObjChest, X: 19, Y: 22})
	a.playMode, a.playingLevel, a.keyDown = true, ed, true
	for range 100 {
		a.updatePlay(ed, 0.02)
	}
	if !a.playPushing || a.playGani != a.pGani(3, "push.gani") {
		t.Fatalf("push %v %q at %v,%v", a.playPushing, a.playGani, a.playX, a.playY)
	}
	a.keyGrab = true
	a.tryPlayGrab()
	a.keyDown, a.keyUp = false, true
	a.updatePlay(ed, 0.02)
	if !a.playGrabbing || a.playGani != a.pGani(4, "pull.gani") {
		t.Fatalf("pull %v %q", a.playGrabbing, a.playGani)
	}
	a.keyGrab = false
	a.updatePlay(ed, 0.02)
	if a.playGrabbing || a.playY >= 320+64 {
		t.Fatal("grab was not released")
	}
}
