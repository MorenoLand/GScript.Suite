package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/level"
)

func TestZeldaPlacementLimits(t *testing.T) {
	a, ed := New(nil), level.New()
	ed.Level.SourceFormat = "zelda"
	for _, id := range []string{"placeNPC", "placeCharacter", "placeChest", "placeSign"} {
		a.placeBuiltin(ed, id, 4*len(ed.Level.Objects)+4, 4)
	}
	if len(ed.Level.Objects) != 1 {
		t.Fatalf("objects %d", len(ed.Level.Objects))
	}
}
