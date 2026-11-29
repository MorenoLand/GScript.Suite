package levelfmt

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestBundledLevels(t *testing.T) {
	for _, name := range []string{"onlinestartlocal.nw", "house1.graal", "start1.graal", "cave1.zelda"} {
		data, err := assets.Read("levels/" + name)
		if err != nil {
			t.Fatal(err)
		}
		lv, err := Decode(data, name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if lv.Width != 64 || lv.Height != 64 {
			t.Fatalf("%s: bad size %dx%d", name, lv.Width, lv.Height)
		}
		nonEmpty := 0
		for _, tile := range lv.Layers[0].Tiles {
			if tile >= 0 {
				nonEmpty++
			}
		}
		if nonEmpty == 0 {
			t.Fatalf("%s: empty layer", name)
		}
		t.Logf("%s: %d objects, %d tiles", name, len(lv.Objects), nonEmpty)
		if name == "house1.graal" {
			for _, o := range lv.Objects {
				t.Logf("  %s at %.0f,%.0f image=%s code=%q", o.Type, o.X, o.Y, o.Image, truncate(o.Code, 160))
			}
		}
	}
}

func TestNWRoundTrip(t *testing.T) {
	data, err := assets.Read("levels/onlinestartlocal.nw")
	if err != nil {
		t.Fatal(err)
	}
	lv, err := DecodeNW(data)
	if err != nil {
		t.Fatal(err)
	}
	out := lv.EncodeNW()
	lv2, err := DecodeNW(out)
	if err != nil {
		t.Fatal(err)
	}
	for i := range lv.Layers[0].Tiles {
		if lv.Layers[0].Tiles[i] != lv2.Layers[0].Tiles[i] {
			t.Fatalf("tile %d differs: %d != %d", i, lv.Layers[0].Tiles[i], lv2.Layers[0].Tiles[i])
		}
	}
	if lv.TilesetName != lv2.TilesetName || lv.TilesetType != lv2.TilesetType {
		t.Fatalf("tileset differs: %+v != %+v", lv.TilesetName, lv2.TilesetName)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
