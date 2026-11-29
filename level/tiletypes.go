package level

import "math"

// TileTypeAt returns the reference editor's tile type at a world pixel. Type
// 22 blocks movement, 20 is throw-through, 21 is jumpable, and 0 is open.
func (e *Editor) TileTypeAt(wx, wy float64) int {
	if e == nil || e.Level == nil || e.Tileset == nil {
		return 0
	}
	tw := 16
	tx := int(math.Floor(wx / float64(tw)))
	ty := int(math.Floor(wy / float64(tw)))
	if tx < 0 || ty < 0 || tx >= e.Level.Width || ty >= e.Level.Height {
		return 22
	}
	tpr := e.Tileset.Bounds().Dx() / tw
	if tpr < 1 {
		tpr = 1
	}
	tt := &tileType0
	if e.Level.TilesetType == 5 {
		return 0
	} else if e.Level.TilesetType != 0 {
		tt = &tileType1
	}
	for li := 0; li < len(e.Level.Layers); li++ {
		idx := e.Level.GetTile(li, tx, ty)
		if idx < 0 {
			continue
		}
		col := idx % tpr
		row := idx / tpr
		tg := (col/16)*512 + (col % 16) + row*16
		if tg >= 0 && tg < len(tt) {
			if t := tt[tg]; t != 0 {
				return int(t)
			}
		}
	}
	return 0
}

// CanStandAt reports whether the player collision box may occupy this point.
func (e *Editor) CanStandAt(cx, cy float64) bool {
	hw, hh := 8.0, 7.0
	pts := [8][2]float64{
		{cx - hw, cy - hh}, {cx, cy - hh}, {cx + hw, cy - hh},
		{cx - hw, cy}, {cx + hw, cy},
		{cx - hw, cy + hh}, {cx, cy + hh}, {cx + hw, cy + hh},
	}
	for _, p := range pts {
		t := e.TileTypeAt(p[0], p[1])
		if t == 22 || t == 20 {
			return false
		}
	}
	return true
}
