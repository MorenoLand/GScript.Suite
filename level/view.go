package level

import (
	"image"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

// History is the number of undo and redo steps available.
func (e *Editor) History() (int, int) { return len(e.undo), len(e.redo) }

// ClearHistory forgets every undo and redo step.
func (e *Editor) ClearHistory() { e.undo, e.redo = nil, nil }

// View is a copy of the editor for rendering the given layers at a pan offset without touching the open view.
func (e *Editor) View(panX, panY int, layers []int) *Editor {
	v := *e
	v.PanX, v.PanY, v.Zoom, v.cache, v.cacheOpSource = panX, panY, 1, nil, nil
	if layers != nil {
		v.Visible = [8]bool{}
		for _, layer := range layers {
			if layer >= 0 && layer < len(v.Visible) {
				v.Visible[layer] = true
			}
		}
	}
	return &v
}

// TileTypeNames names the collision types of the tile tables.
var TileTypeNames = map[int]string{0: "normal", 2: "hurt", 3: "chair", 4: "bed_upper", 5: "bed_lower", 6: "swamp", 7: "lava_swamp", 8: "shallow_water", 9: "hole_9", 10: "hole_10", 11: "water", 12: "lava", 20: "throw_through", 21: "jumping", 22: "blocking"}

// TileType is the collision type of a Graal tile id in one of the tile type tables.
func TileType(id, table int) int {
	tt := &tileType0
	if table == 5 {
		return 0
	} else if table != 0 {
		tt = &tileType1
	}
	if id < 0 || id >= len(tt) {
		return 0
	}
	return int(tt[id])
}

// NPCImageSize is the size of the image an NPC shows, or 32x32 without one.
func NPCImageSize(o levelfmt.Object) image.Point {
	if img, _, src := npcImage(o); img != nil {
		return src.Size()
	}
	return image.Pt(32, 32)
}
