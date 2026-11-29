package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

func TestMovieEndingKeys(t *testing.T) {
	it := &gani.MovieItem{Frames: map[int]string{0: "chat=hi,text=", 10: "visible=true"}}
	if !movieEndsEarlier(it, 10, "chat") || movieEndsEarlier(it, 10, "text") || movieEndsEarlier(it, 0, "chat") || movieEndsEarlier(it, 10, "ani") {
		t.Fatal("unexpected result")
	}
}

func TestGroundTile4095(t *testing.T) {
	level, err := levelfmt.DecodeNW([]byte("GLEVNW01\nBOARD 0 0 1 0 //\nBOARD 0 0 1 1 //\n"))
	if err != nil {
		t.Fatal(err)
	}
	if level.Layers[0].Tiles[0] != 4095 {
		t.Fatalf("ground tile %d", level.Layers[0].Tiles[0])
	}
}
