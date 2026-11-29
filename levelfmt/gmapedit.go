package levelfmt

import (
	"math"
	"slices"
)

// Clone is an independent copy of the map's terrain.
func (g *GMap) Clone() *GMap {
	if g == nil {
		return nil
	}
	c := *g
	c.HeightMap, c.RandomSeeds, c.levels, c.Overrides = slices.Clone(g.HeightMap), slices.Clone(g.RandomSeeds), slices.Clone(g.levels), nil
	for _, o := range g.Overrides {
		copied := *o
		c.Overrides = append(c.Overrides, &copied)
	}
	return &c
}

// Extents is the lowest and highest terrain height.
func (g *GMap) Extents() (float64, float64) {
	low, high := math.Inf(1), math.Inf(-1)
	for _, level := range g.levels {
		low, high = min(low, slices.Min(level)), max(high, slices.Max(level))
	}
	if len(g.levels) == 0 {
		return 0, 0
	}
	return low, high
}

// SetHeightSpot sets a hand placed height on every eighth tile, in each member level that shares the point.
func (g *GMap) SetHeightSpot(x, y int, value float64) bool {
	if len(g.levels) == 0 || x < 0 || y < 0 || x > g.Width*64 || y > g.Height*64 || x%8 != 0 || y%8 != 0 {
		return false
	}
	shared := func(v, count int) (out []int) {
		if v/64 < count {
			out = append(out, v/64)
		}
		if v%64 == 0 && v >= 64 {
			out = append(out, v/64-1)
		}
		return out
	}
	changed := false
	for _, mx := range shared(x, g.Width) {
		for _, my := range shared(y, g.Height) {
			index := my*g.Width + mx
			if index >= len(g.MemberNames) {
				continue
			}
			var override *GMapOverride
			if i := slices.IndexFunc(g.Overrides, func(o *GMapOverride) bool { return o.Name == g.MemberNames[index] }); i >= 0 {
				override = g.Overrides[i]
			} else {
				override = &GMapOverride{Name: g.MemberNames[index]}
				for sy := range gmapGrid {
					for sx := range gmapGrid {
						override.Samples[sy*gmapGrid+sx] = g.levels[index][sy*8*gmapField+sx*8]
					}
				}
				g.Overrides = append(g.Overrides, override)
			}
			sample := (y-my*64)/8*gmapGrid + (x-mx*64)/8
			if override.Samples[sample] == value {
				continue
			}
			override.Samples[sample] = value
			g.levels[index] = g.generateLevel(mx, my)
			changed = true
		}
	}
	if changed {
		g.Modified, g.HasTerrain = true, true
	}
	return changed
}

// ShiftAll raises or lowers the whole terrain.
func (g *GMap) ShiftAll(delta float64) {
	if delta == 0 {
		return
	}
	for i := range g.HeightMap {
		g.HeightMap[i] += delta
	}
	for _, o := range g.Overrides {
		for i := range o.Samples {
			o.Samples[i] += delta
		}
	}
	g.generateFields()
	g.Modified, g.HasTerrain = true, true
}

// ClearOverrides discards every hand placed height.
func (g *GMap) ClearOverrides() {
	if len(g.Overrides) == 0 {
		return
	}
	g.Overrides = nil
	g.generateFields()
	g.Modified = true
}

// Ready reports whether the member height fields have been generated.
func (g *GMap) Ready() bool { return g.Width > 0 && g.Height > 0 && len(g.levels) == g.Width*g.Height }

// Sample is the height at a whole tile position of the map.
func (g *GMap) Sample(x, y int) float64 { return g.sample(x, y) }

// Corners returns the north west, north east, south west and south east heights of one member tile.
func (g *GMap) Corners(levelX, levelY, tileX, tileY int) [4]float64 {
	field, at := g.levels[levelY*g.Width+levelX], tileY*gmapField+tileX
	return [4]float64{field[at], field[at+1], field[at+gmapField], field[at+gmapField+1]}
}

// Field identifies one member's generated height field, which is replaced whenever its heights change.
func (g *GMap) Field(levelX, levelY int) *float64 { return &g.levels[levelY*g.Width+levelX][0] }
