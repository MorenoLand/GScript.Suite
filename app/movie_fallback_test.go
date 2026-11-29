package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
)

func TestMovieSubSoundFiles(t *testing.T) {
	sub := &gani.Animation{Frames: []gani.Frame{
		{Sounds: []gani.Sound{{FileName: "a.wav", Tag: 1}, {FileName: "b.wav", Tag: 3}}},
		{Sounds: []gani.Sound{{FileName: "c.wav", Tag: 3}}},
		{Sounds: []gani.Sound{{FileName: "d.wav", Tag: 1}}},
		{Sounds: []gani.Sound{{FileName: "e.wav", Tag: 3}}},
	}}
	if got := movieSubSoundFiles(sub, 0); len(got) != 2 || got[1] != "b.wav" {
		t.Fatalf("frame0 %v", got)
	}
	if got := movieSubSoundFiles(sub, 3); len(got) != 1 || got[0] != "e.wav" {
		t.Fatalf("frame3 %v", got)
	}
	if got := movieSubSoundFiles(sub, 1); len(got) != 0 {
		t.Fatalf("frame1 %v", got)
	}
}

func TestMovieSoundAt(t *testing.T) {
	it := &gani.MovieItem{ID: 3, Frames: map[int]string{5: "file=a.wav", 10: "file=b.wav"}}
	if got := movieSoundAt(it, map[string]string{"file": "a.wav"}, 5); got != "a.wav" {
		t.Fatalf("first key %q", got)
	}
	if got := movieSoundAt(it, map[string]string{"file": "a.wav"}, 6); got != "" {
		t.Fatalf("non-key frame %q", got)
	}
	if got := movieSoundAt(&gani.MovieItem{}, map[string]string{"file": "a.wav"}, 0); got != "" {
		t.Fatalf("empty item %q", got)
	}
}

func TestMovieDefaultOverrides(t *testing.T) {
	state := map[string]string{"head": "hat.png", "body": "", "sword": "sword.png", "attr3": "extra.png", "playerlook": "false"}
	ov := movieDefaultOverrides(state)
	if ov["HEAD"] != "hat.png" || ov["BODY"] != movieEmptyDefault || ov["SWORD"] != "sword.png" || ov["ATTR3"] != "extra.png" {
		t.Fatalf("overrides %v", ov)
	}
	if movieDefaultOverrides(map[string]string{"playerlook": "true", "head": "hat.png"}) != nil {
		t.Fatal("playerlook should suppress overrides")
	}
}

func TestMovieActorFallback(t *testing.T) {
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
	gv.frame = 0
	it.Frames[0] = "name=Fallback,dir=2,layer=1,visible=true,dx=0,dy=0,ani=missing.gani,chat="
	if a.movieShadowSprite(an) == nil {
		t.Fatal("no shadow sprite")
	}
	if a.movieSpriteByType(an, "BODY", 2, nil) == nil {
		t.Fatal("no body sprite")
	}
	if a.movieSpriteByType(an, "HEAD", 2, nil) == nil {
		t.Fatal("no head sprite")
	}
	renderTo(t, a, "movie-fallback-actor")
	gv.frame = 7
	renderTo(t, a, "movie-fallback-walk")
}
