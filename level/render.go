package level

import (
	"cmp"
	"image"
	"image/color"
	"slices"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// RenderOptions controls optional overlays.
type RenderOptions struct {
	ShowGrid         bool
	ShowLinks        bool
	ShowSigns        bool
	ShowNPCs         bool
	Fade             bool
	HoverX           int
	HoverY           int
	ShowHover        bool
	Selection        *Selection
	SelectionHandles bool
	Void             color.NRGBA
	PlayFlowers      bool
	FlowerTime       float64
	Smooth           bool
	ShowPlaceholders bool
	GifAnimations    bool
	GifTime          float64
	HideCharacters   bool
	HideChests       bool
	NickSize         int
	ChatSize         int
	BelowSelection   func()
	Actor            func()
	ActorDepth       float64
}

// Selection is an inclusive tile rectangle.
type Selection struct {
	Active         bool
	X1, Y1, X2, Y2 int
}

// Normalized returns the selection in min/max order.
func (s Selection) Normalized() (int, int, int, int) {
	if s.X1 > s.X2 {
		s.X1, s.X2 = s.X2, s.X1
	}
	if s.Y1 > s.Y2 {
		s.Y1, s.Y2 = s.Y2, s.Y1
	}
	return s.X1, s.Y1, s.X2, s.Y2
}

// Render draws the level viewport into r. The caller handles input.
func Render(c *ui.Context, r image.Rectangle, ed *Editor, opt RenderOptions) {
	if r.Empty() || ed == nil || ed.Level == nil {
		return
	}
	z := ed.Scale()
	step := Scaled(16, z)
	void := c.Th.CanvasVoid
	if opt.Void.A != 0 {
		void = opt.Void
	}
	ui.WithClip(c.Ops(), r, func() {
		ui.Fill(c.Ops(), r, void)
		levelRect := image.Rect(0, 0, ed.Level.Width*step, ed.Level.Height*step).Add(r.Min.Add(image.Pt(ed.PanX, ed.PanY)))
		if terrain := ed.Terrain(); terrain != nil {
			minTX := (-ed.PanX) / step
			minTY := (-ed.PanY) / step
			maxTX := (r.Dx() - ed.PanX) / step
			maxTY := (r.Dy() - ed.PanY) / step
			if minTX < 0 {
				minTX = 0
			}
			if minTY < 0 {
				minTY = 0
			}
			if maxTX >= ed.Level.Width {
				maxTX = ed.Level.Width - 1
			}
			if maxTY >= ed.Level.Height {
				maxTY = ed.Level.Height - 1
			}
			drawTerrain(c, r, ed, terrain, z, opt.Smooth)
			for layer := 1; layer < len(ed.Level.Layers); layer++ {
				if layer >= len(ed.Visible) || ed.Visible[layer] {
					drawLayer(c, r, ed, layer, minTX, minTY, maxTX, maxTY, z)
				}
			}
		} else {
			ui.Fill(c.Ops(), levelRect, color.NRGBA{R: 0x00, G: 0x64, B: 0x00, A: 255})
			ed.DrawTiles(c.Ops(), r, levelRect.Min, z, !opt.Smooth)
		}
		if opt.PlayFlowers {
			drawPlayFlowers(c, r, ed, opt.FlowerTime, z, opt.Smooth)
		}

		if opt.ShowGrid {
			if step >= 6 {
				gridCol := color.NRGBA{R: 160, G: 240, B: 180, A: 50}
				gx0 := max(r.Min.X, levelRect.Min.X)
				gx1 := min(r.Max.X, levelRect.Max.X)
				gy0 := max(r.Min.Y, levelRect.Min.Y)
				gy1 := min(r.Max.Y, levelRect.Max.Y)
				for x := 0; x <= ed.Level.Width; x++ {
					sx := r.Min.X + ed.PanX + x*step
					if sx >= gx0 && sx <= gx1 {
						if sx == gx1 {
							sx--
						}
						ui.Fill(c.Ops(), image.Rect(sx, gy0, sx+1, gy1), gridCol)
					}
				}
				for y := 0; y <= ed.Level.Height; y++ {
					sy := r.Min.Y + ed.PanY + y*step
					if sy >= gy0 && sy <= gy1 {
						if sy == gy1 {
							sy--
						}
						ui.Fill(c.Ops(), image.Rect(gx0, sy, gx1, sy+1), gridCol)
					}
				}
			}
		}

		drawObjects(c, r, ed, z, opt)

		if opt.ShowHover {
			tx, ty := opt.HoverX, opt.HoverY
			if tx >= 0 && ty >= 0 && tx < ed.Level.Width && ty < ed.Level.Height {
				corner := ed.SurfacePoint(float64(tx), float64(ty), float64(tx)+0.5, float64(ty)+0.5)
				sx := r.Min.X + ed.PanX + corner.X
				sy := r.Min.Y + ed.PanY + corner.Y
				bw, bh := ed.BrushW, ed.BrushH
				if bw < 1 {
					bw = 1
				}
				if bh < 1 {
					bh = 1
				}
				hr := image.Rect(sx, sy, sx+bw*step, sy+bh*step)
				ui.Stroke(c.Ops(), hr, max(1, int(z/2)), color.NRGBA{R: 255, G: 255, B: 255, A: 200})
			}
		}
		if opt.BelowSelection != nil {
			opt.BelowSelection()
		}
		if opt.Selection != nil && opt.Selection.Active {
			x1, y1, x2, y2 := opt.Selection.Normalized()
			origin := r.Min.Add(image.Pt(ed.PanX, ed.PanY))
			at := func(x, y float64) image.Point { return origin.Add(ed.SurfacePoint(x, y, x, y)) }
			left, top, right, bottom := float64(x1), float64(y1), float64(x2+1), float64(y2+1)
			pink := color.NRGBA{R: 255, G: 105, B: 180, A: 255}
			fill := color.NRGBA{R: 255, G: 105, B: 180, A: 64}
			if ed.Terrain() == nil {
				sel := image.Rectangle{Min: at(left, top), Max: at(right, bottom)}
				ui.Fill(c.Ops(), sel, fill)
				ui.Stroke(c.Ops(), sel, 1, pink)
			} else {
				var path clip.Path
				path.Begin(c.Ops())
				path.MoveTo(layout.FPt(at(left, top)))
				line := func(x, y float64) { path.LineTo(layout.FPt(at(x, y))) }
				for x := left + 1; x <= right; x++ {
					line(x, top)
				}
				for y := top + 1; y <= bottom; y++ {
					line(right, y)
				}
				for x := right - 1; x >= left; x-- {
					line(x, bottom)
				}
				for y := bottom - 1; y >= top; y-- {
					line(left, y)
				}
				path.Close()
				outline := path.End()
				paint.FillShape(c.Ops(), fill, clip.Outline{Path: outline}.Op())
				paint.FillShape(c.Ops(), pink, clip.Stroke{Path: outline, Width: 1.5}.Op())
			}
			if opt.SelectionHandles {
				hs := max(Scaled(3, z), 5)
				mx, my := (left+right)/2, (top+bottom)/2
				pts := []image.Point{at(left, top), at(mx, top), at(right, top), at(right, my), at(right, bottom), at(mx, bottom), at(left, bottom), at(left, my)}
				for _, p := range pts {
					hr := image.Rect(p.X-hs/2, p.Y-hs/2, p.X-hs/2+hs, p.Y-hs/2+hs)
					ui.Fill(c.Ops(), hr, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
					ui.Stroke(c.Ops(), hr, 1, pink)
				}
			}
		}
	})
}

func drawLayer(c *ui.Context, r image.Rectangle, ed *Editor, layer, minTX, minTY, maxTX, maxTY int, z float64) {
	if layer < 0 || layer >= len(ed.Level.Layers) || ed.Tileset == nil {
		return
	}
	step := Scaled(16, z)
	tiles := ed.Level.Layers[layer].Tiles
	for ty := minTY; ty <= maxTY; ty++ {
		for tx := minTX; tx <= maxTX; tx++ {
			idx := tiles[ty*ed.Level.Width+tx]
			if idx < 0 {
				if layer != 0 {
					continue
				}
				idx = 0
			}
			src := ed.TileRect(idx)
			if src.Max.X > ed.Tileset.Bounds().Max.X || src.Max.Y > ed.Tileset.Bounds().Max.Y {
				if layer == 0 {
					continue
				}
				src = ed.TileRect(0)
			}
			sx := r.Min.X + ed.PanX + tx*step
			sy := r.Min.Y + ed.PanY + ty*step
			dst := image.Rect(sx, sy, sx+step, sy+step)
			if !dst.Overlaps(r) {
				continue
			}
			ui.DrawSubImage(c.Ops(), ed.Tileset, src, dst, true)
		}
	}
}

func drawPlayFlowers(c *ui.Context, r image.Rectangle, ed *Editor, t, z float64, smooth bool) {
	if ed == nil || ed.Tileset == nil || z <= 0 {
		return
	}
	step := Scaled(16, z)
	minTX := (-ed.PanX) / step
	minTY := (-ed.PanY) / step
	maxTX := (r.Dx() - ed.PanX) / step
	maxTY := (r.Dy() - ed.PanY) / step
	if minTX < 0 {
		minTX = 0
	}
	if minTY < 0 {
		minTY = 0
	}
	if maxTX >= ed.Level.Width {
		maxTX = ed.Level.Width - 1
	}
	if maxTY >= ed.Level.Height {
		maxTY = ed.Level.Height - 1
	}
	frames := [4]int{128, 453, 454, 455}
	for li := 0; li < len(ed.Level.Layers); li++ {
		if li < len(ed.Visible) && !ed.Visible[li] {
			continue
		}
		tiles := ed.Level.Layers[li].Tiles
		for ty := minTY; ty <= maxTY; ty++ {
			for tx := minTX; tx <= maxTX; tx++ {
				idx := tiles[ty*ed.Level.Width+tx]
				if idx != 128 && idx != 453 && idx != 454 && idx != 455 {
					continue
				}
				frameTime := 0.14 + float64((tx*17+ty*31)%7)*0.018
				offset := float64((tx*43+ty*19)%23) * 0.037
				f := frames[int((t+offset)/frameTime)%4]
				src := ed.TileRect(f)
				if src.Max.X > ed.Tileset.Bounds().Max.X || src.Max.Y > ed.Tileset.Bounds().Max.Y {
					continue
				}
				sx := r.Min.X + ed.PanX + tx*step
				sy := r.Min.Y + ed.PanY + ty*step
				ui.DrawSubImage(c.Ops(), ed.Tileset, src, image.Rect(sx, sy, sx+step, sy+step), !smooth)
			}
		}
	}
}

func drawObjects(c *ui.Context, r image.Rectangle, ed *Editor, z float64, opt RenderOptions) {
	reach, near := r.Inset(-Scaled(2048, z)), r.Inset(-Scaled(128, z))
	visible := func(o levelfmt.Object) (image.Point, bool) {
		at := ed.ObjectOrigin(o, r, z)
		return at, at.In(reach) && (at.In(near) || ScaledRect(ObjectBounds(o), z).Add(at).Overlaps(r))
	}
	draw := func(o levelfmt.Object) {
		if at, ok := visible(o); ok {
			DrawObject(c, at, o, z, opt)
		}
	}
	if opt.Actor == nil {
		for _, o := range ed.Level.Objects {
			draw(o)
		}
		return
	}
	type item struct {
		o     levelfmt.Object
		depth float64
	}
	var sorted []item
	for _, o := range ed.Level.Objects {
		if _, ok := visible(o); ok && (o.Type == levelfmt.ObjNPC || o.Type == levelfmt.ObjBaddy) {
			sorted = append(sorted, item{o, objectDepth(ed.Placed(o))})
		} else {
			draw(o)
		}
	}
	slices.SortStableFunc(sorted, func(a, b item) int { return cmp.Or(cmp.Compare(a.depth, b.depth), cmp.Compare(a.o.X, b.o.X)) })
	actor := opt.Actor
	for _, s := range sorted {
		if actor != nil && s.depth > opt.ActorDepth {
			actor()
			actor = nil
		}
		draw(s.o)
	}
	if actor != nil {
		actor()
	}
}

// ObjectOrigin is the screen point of an object's position inside the viewport r.
func (ed *Editor) ObjectOrigin(o levelfmt.Object, r image.Rectangle, z float64) image.Point {
	o = ed.Placed(o)
	return image.Pt(r.Min.X+ed.PanX+Scaled(int(o.X*16), z), r.Min.Y+ed.PanY+Scaled(int(o.Y*16), z)+Scaled(ed.TerrainOffset(int(o.X), int(o.Y)), z))
}

// TilesetRender draws the tileset palette and returns the clicked tile index.
func TilesetRender(c *ui.Context, r image.Rectangle, ed *Editor, zoom, scroll int, selected int) (int, int) {
	clicked := -1
	if ed.Tileset == nil {
		return -1, 0
	}
	ui.Fill(c.Ops(), r, c.Th.PanelDark)
	ui.WithClip(c.Ops(), r, func() {
		ts := ed.Tileset.Bounds()
		destW := ts.Dx() * zoom
		destH := ts.Dy() * zoom
		ox := r.Min.X - scroll
		oy := r.Min.Y
		ui.DrawImage(c.Ops(), ed.Tileset, image.Rect(ox, oy, ox+destW, oy+destH), true)
		if selected >= 0 {
			src := ed.TileRect(selected)
			sx := ox + src.Min.X*zoom
			sy := oy + src.Min.Y*zoom
			sr := image.Rect(sx, sy, sx+16*zoom, sy+16*zoom)
			ui.Stroke(c.Ops(), sr, max(1, zoom/2), color.NRGBA{R: 255, G: 0, B: 0, A: 255})
		}
	})
	maxScroll := ed.Tileset.Bounds().Dx()*zoom - r.Dx()
	if maxScroll < 0 {
		maxScroll = 0
	}
	return clicked, maxScroll
}

// TileIndexAt returns the tile under a point in the tileset palette.
func (ed *Editor) TileIndexAt(x, y, zoom, scroll int) int {
	if ed.Tileset == nil || zoom < 1 {
		return -1
	}
	tx := (x + scroll) / (16 * zoom)
	ty := y / (16 * zoom)
	if tx < 0 || ty < 0 {
		return -1
	}
	tpr := ed.Tileset.Bounds().Dx() / 16
	if tx >= tpr || ty >= ed.Tileset.Bounds().Dy()/16 {
		return -1
	}
	return ty*ed.TileColumns() + tx
}

// TilePreview draws one tile.
func (ed *Editor) TilePreview(c *ui.Context, r image.Rectangle, idx int) {
	if ed.Tileset == nil {
		return
	}
	ui.DrawSubImage(c.Ops(), ed.Tileset, ed.TileRect(idx), r, true)
}
