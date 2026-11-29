package app

import (
	"strings"

	"github.com/MorenoLand/GScript.Suite2/level"
)

// zeldaBlocked reports whether a built-in object cannot be stored by the level's .zelda format.
func zeldaBlocked(ed *level.Editor, id string) bool {
	return ed != nil && (ed.Level.SourceFormat == "zelda" || strings.HasSuffix(strings.ToLower(ed.Name), ".zelda")) && (id == "placeNPC" || id == "placeCharacter" || id == "placeChest")
}
