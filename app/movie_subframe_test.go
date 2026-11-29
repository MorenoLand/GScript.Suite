package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/gani"
)

func TestMovieSubFrame(t *testing.T) {
	sub := &gani.Animation{Loop: true, Frames: []gani.Frame{{Duration: 50}, {Duration: 100}, {Duration: 50}}}
	it := &gani.MovieItem{Kind: "CHAR", Frames: map[int]string{0: "ani=walk", 2: "ani=idle"}}
	cases := []struct{ frame, want int }{
		{0, 0}, {1, 1}, {2, 0}, {3, 1}, {4, 1}, {5, 2}, {6, 0},
	}
	for _, c := range cases {
		if got := movieSubFrame(it, sub, c.frame); got != c.want {
			t.Fatalf("subframe(%d)=%d want %d", c.frame, got, c.want)
		}
	}
	sub.Loop = false
	if got := movieSubFrame(it, sub, 9); got != 2 {
		t.Fatalf("non-loop subframe=%d want 2", got)
	}
}
