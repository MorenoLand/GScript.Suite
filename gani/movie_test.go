package gani

import "testing"

func TestMovieRoundTrip(t *testing.T) {
	a := &Animation{Movie: true, FrameCount: 100, Sprites: map[int]*Sprite{}, Defaults: map[string]string{}}
	a.MovieItems = []MovieItem{
		{ID: 0, Kind: "CHAR", Name: "Actor0", Frames: map[int]string{0: "dx=-16,dy=-24,name=Actor0,ani=idle,dir=2,layer=1,visible=true"}},
		{ID: 1, Kind: "TEXT", Name: "Text1", Frames: map[int]string{0: `text=Hello, world,font=Tempus Sans ITC,color=FFFFFF,zoom=1`}},
	}
	data := a.Encode()
	b, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Movie || len(b.MovieItems) != 2 {
		t.Fatalf("movie=%v items=%d", b.Movie, len(b.MovieItems))
	}
	if b.MovieItems[1].Frames[0] != a.MovieItems[1].Frames[0] {
		t.Fatalf("text state %q != %q", b.MovieItems[1].Frames[0], a.MovieItems[1].Frames[0])
	}
}
