package level

import (
	"image"
	"image/draw"
	"math"
	"slices"

	"gioui.org/op/paint"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type terrainMember struct {
	field   *float64
	tileset image.Image
	tiles   []int
	op      paint.ImageOp
	top     int
}

// Terrain returns the map terrain when the open document has generated height data.
func (e *Editor) Terrain() *levelfmt.GMap {
	if e.GMap != nil && e.GMap.HasTerrain && e.GMap.Ready() {
		return e.GMap
	}
	return nil
}

// ClearTile empties a selected cell, leaving a hole in the terrain surface.
func (e *Editor) ClearTile(x, y, fill int) {
	if e.Terrain() != nil && x >= 0 && y >= 0 && x < e.Level.Width && y < e.Level.Height {
		if e.Holes == nil {
			e.Holes = map[int]bool{}
		}
		e.Holes[y*e.Level.Width+x] = true
		if e.Layer == 0 {
			return
		}
	}
	e.Level.SetTile(e.Layer, x, y, fill)
}

// PlaceTile writes a stamped tile, which on terrain always lands on the ground layer.
func (e *Editor) PlaceTile(x, y, tile int) {
	layer := e.Layer
	if e.Terrain() != nil {
		layer = 0
		if tile >= 0 {
			delete(e.Holes, y*e.Level.Width+x)
		}
	}
	e.Level.SetTile(layer, x, y, tile)
}

func terrainWord(tile int) int {
	tile = max(0, tile)
	return tile%128/16*512 + tile%16 + tile/128*16
}

func terrainSource(word int, corners [4]float64, tileX, tileY int) (int, int) {
	thresholds := [7]float64{0, 3, 4, 5, 25, 55, 65}
	offsets := [16][2]int{{7, 8}, {0, 0}, {2, 0}, {1, 0}, {0, 2}, {0, 1}, {3, 0}, {4, 2}, {2, 2}, {4, 0}, {2, 1}, {3, 2}, {1, 2}, {4, 1}, {3, 1}, {1, 1}}
	x, y := ((word>>9)<<4+word&15)*16, (word>>4&31)*16
	matched, variant := x != 0 || y != 0, false
	for band := len(thresholds) - 1; band >= 0 && !matched; band-- {
		mask := 0
		for i, bit := range [4]int{8, 4, 2, 1} {
			if corners[i] >= thresholds[band] {
				mask |= bit
			}
		}
		if mask > 14 {
			x, y, matched, variant = ((band+1)>>1)*256, ((band+1)&1)*256, true, true
		} else if mask != 0 {
			x, y, matched = (band>>1)*256+128+offsets[mask][0]*16, (band&1)*256+offsets[mask][1]*16, true
		}
	}
	if !matched || variant {
		sum := corners[0] + corners[1] + corners[2] + corners[3]
		if r := int(math.Floor(math.Max(0, sum-math.Floor(sum+0.0001))*1000+0.0001)) & 0xff; r < 0x3f {
			x, y = x+((r+1)&7)*16, y+((r+1)>>3)*16
		} else {
			x, y = x+((tileX&3)<<4), y+0x40+(tileY&3)*16
		}
	}
	return x, y
}

func floorEps(v float64) int { return int(math.Floor(v + 0.0001)) }

// renderTerrainMember projects one member level's tiles over its height field with water and slope shading.
func renderTerrainMember(g *levelfmt.GMap, tileset *image.NRGBA, tiles []int, memberX, memberY int) (*image.NRGBA, int) {
	low, high := g.Extents()
	top := int(math.Ceil(math.Max(0, high) * 16))
	width, height := MemberSize*16, MemberSize*16+top+int(math.Ceil(math.Max(0, -low)*16))+1
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	clamp := func(v int) uint8 { return uint8(max(0, min(255, v))) }
	tsW, tsH := tileset.Rect.Dx(), tileset.Rect.Dy()
	for tileY := range MemberSize {
		for tileX := range MemberSize {
			tile := tiles[tileY*MemberSize+tileX]
			if tile == -2 {
				continue
			}
			worldX, worldY := memberX*MemberSize+tileX, memberY*MemberSize+tileY
			corners := g.Corners(memberX, memberY, tileX, tileY)
			sourceX, sourceY := terrainSource(terrainWord(tile), corners, tileX, tileY)
			waterX, waterY := sourceX&0xff, (sourceY&0xff)+0x30
			hasWater := min(corners[0], corners[1], corners[2], corners[3]) < 0
			allWater := max(corners[0], corners[1], corners[2], corners[3]) < 0
			va, vb, vc, vd := floorEps(corners[0]*384), floorEps(corners[1]*384), floorEps(corners[2]*384), floorEps(corners[3]*384)
			gradient := func(x0, y0, x1, y1 int) int { return floorEps((g.Sample(x1, y1) - g.Sample(x0, y0)) * 512) }
			g0, g1 := gradient(worldX, worldY-1, worldX, worldY+1), gradient(worldX+1, worldY, worldX+1, worldY+2)
			g2, g3 := gradient(worldX, worldY, worldX, worldY+2), gradient(worldX+1, worldY-1, worldX+1, worldY+1)
			originY := float64(top + tileY*16)
			start, end := originY-corners[0]*16, originY+16-corners[2]*16
			for column := range 16 {
				first, last := max(0, floorEps(start)), min(height, floorEps(end))
				step := 256
				if span := end - start; span != 0 {
					step = floorEps(16 / span * 256)
				}
				accumulator := 0
				if start < 0 {
					accumulator = floorEps(-start) * step
				}
				for destY := first; destY < last; destY++ {
					if row := accumulator >> 8; row >= 0 && row < 16 {
						left, right := va+(((vc-va)*row)>>4), vb+(((vd-vb)*row)>>4)
						plane := left + (((right - left) * column) >> 4)
						water := hasWater && plane < 0
						gTop, gBottom := g0+(((g2-g0)*row)>>4), g3+(((g1-g3)*row)>>4)
						shade := max(0, min(0x3f, ((gTop+(((gBottom-gTop)*column)>>4))>>4)+0x20))
						px, py := sourceX+column, sourceY+row
						if water && !allWater {
							px, py = waterX+column, waterY+row
						}
						if px >= 0 && py >= 0 && px < tsW && py < tsH {
							at := py*tileset.Stride + px*4
							r, gr, b := int(tileset.Pix[at]), int(tileset.Pix[at+1]), int(tileset.Pix[at+2])
							dst := out.Pix[destY*out.Stride+(tileX*16+column)*4:]
							if water {
								delta := -plane
								ws := 0xc0
								if delta < 0xc00 {
									ws = (delta >> 4) & 0xff
								}
								if delta < 0x180 {
									ws = (delta >> 5) + ws - 0xc0
								}
								blue := clamp(0xf0 - ws)
								if ws < -0xf {
									blue = 0xff
								}
								dst[0], dst[1], dst[2], dst[3] = clamp(r-ws), clamp(gr-ws), blue, 0xff
							} else {
								dst[0], dst[1], dst[2], dst[3] = clamp(r-shade), clamp(gr-shade), clamp(b-shade), 0xff
							}
						}
					}
					accumulator += step
				}
				start += corners[0] - corners[1]
				end += corners[2] - corners[3]
			}
		}
	}
	return out, top
}

func (e *Editor) terrainTileset() *image.NRGBA {
	if e.terrainPixSource != e.Tileset || e.terrainPix == nil {
		bounds := e.Tileset.Bounds()
		pix := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
		draw.Draw(pix, pix.Rect, e.Tileset, bounds.Min, draw.Src)
		e.terrainPix, e.terrainPixSource = pix, e.Tileset
	}
	return e.terrainPix
}

func (e *Editor) memberTerrain(g *levelfmt.GMap, memberX, memberY int) *terrainMember {
	tiles := make([]int, MemberSize*MemberSize)
	layer := e.Level.Layers[0].Tiles
	for ty := range MemberSize {
		for tx := range MemberSize {
			x, y := memberX*MemberSize+tx, memberY*MemberSize+ty
			tile := -2
			if at := y*e.Level.Width + x; x < e.Level.Width && y < e.Level.Height && !e.Holes[at] {
				tile = max(0, layer[at])
			}
			tiles[ty*MemberSize+tx] = tile
		}
	}
	key, field := memberY*g.Width+memberX, g.Field(memberX, memberY)
	if m := e.terrainCache[key]; m != nil && m.field == field && m.tileset == e.Tileset && slices.Equal(m.tiles, tiles) {
		return m
	}
	img, top := renderTerrainMember(g, e.terrainTileset(), tiles, memberX, memberY)
	m := &terrainMember{field: field, tileset: e.Tileset, tiles: tiles, op: paint.NewImageOp(img), top: top}
	if e.terrainCache == nil {
		e.terrainCache = map[int]*terrainMember{}
	}
	e.terrainCache[key] = m
	return m
}

func drawTerrain(c *ui.Context, r image.Rectangle, ed *Editor, g *levelfmt.GMap, z int, smooth bool) {
	if ed.Tileset == nil || len(ed.Level.Layers) == 0 || !ed.Visible[0] {
		return
	}
	low, high := g.Extents()
	reach := int(math.Ceil(math.Max(math.Abs(low), math.Abs(high))*16)) + 32
	size := MemberSize * 16
	for my := range g.Height {
		for mx := range g.Width {
			origin := r.Min.Add(image.Pt(ed.PanX+mx*size*z, ed.PanY+my*size*z))
			if !image.Rect(origin.X, origin.Y-reach*z, origin.X+size*z, origin.Y+(size+reach)*z).Overlaps(r) {
				continue
			}
			m := ed.memberTerrain(g, mx, my)
			at := origin.Sub(image.Pt(0, m.top*z))
			bounds := image.Rectangle{Max: m.op.Size()}
			ui.DrawImageOp(c.Ops(), m.op, bounds, image.Rectangle{Min: at, Max: at.Add(bounds.Max.Mul(z))}, !smooth)
		}
	}
}
