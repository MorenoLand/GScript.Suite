package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestMovieKeyNavigation(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	an.Movie = true
	an.FrameCount = 100
	a.movieAddItem(an, gv, "CHAR")
	it := a.movieSelectedItem(an, gv)
	if it == nil {
		t.Fatal("no selected movie item")
	}
	for _, f := range []int{2, 7, 12} {
		gv.frame = f
		a.movieAddKey(an, gv)
	}
	if len(it.Frames) != 4 {
		t.Fatalf("keys %d, want 4", len(it.Frames))
	}
	gv.frame = 12
	a.movieKeyNav(an, gv, -1)
	if gv.frame != 7 {
		t.Fatalf("prev key frame %d, want 7", gv.frame)
	}
	a.movieKeyNav(an, gv, -1)
	if gv.frame != 2 {
		t.Fatalf("second prev frame %d, want 2", gv.frame)
	}
	a.movieKeyNav(an, gv, 1)
	if gv.frame != 7 {
		t.Fatalf("next key frame %d, want 7", gv.frame)
	}
	a.movieDeleteKey(an, gv)
	if _, ok := it.Frames[7]; ok {
		t.Fatal("delete key left frame 7")
	}
	gv.frame = 9
	a.movieAddKey(an, gv)
	if _, ok := it.Frames[9]; !ok {
		t.Fatal("add key missing frame 9")
	}
	if len(it.Frames) != 4 {
		t.Fatalf("keys after add/delete %d, want 4", len(it.Frames))
	}
}
