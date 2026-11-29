package gani

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestEncodeParseStable(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	out := a.Encode()
	b, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Frames) != len(b.Frames) {
		t.Fatalf("frames %d != %d", len(a.Frames), len(b.Frames))
	}
	if len(a.Sprites) != len(b.Sprites) {
		t.Fatalf("sprites %d != %d", len(a.Sprites), len(b.Sprites))
	}
	for i := range a.Frames {
		for d := 0; d < 4; d++ {
			if len(a.Frames[i].Dirs[d]) != len(b.Frames[i].Dirs[d]) {
				t.Fatalf("frame %d dir %d pieces %d != %d", i, d, len(a.Frames[i].Dirs[d]), len(b.Frames[i].Dirs[d]))
			}
		}
	}
}

func TestExportGIF(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	out, err := EncodeGIF(a, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 100 {
		t.Fatalf("gif too small: %d", len(out))
	}
}
