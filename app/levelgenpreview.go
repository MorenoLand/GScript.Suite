package app

import (
	"image"
	"image/color"
	"math"

	"gioui.org/io/pointer"
	"gioui.org/op/clip"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type lgPreview struct {
	Show, stale bool
	editor      *level.Editor
	zoom        float64
	pan, last   image.Point
	area        ui.PointerArea
}

func (g *levelGenTool) togglePreview(width int) {
	p := &g.Preview
	p.Show, p.stale, p.zoom, p.pan = !p.Show, true, 1, image.Point{}
	if p.Show {
		g.PanX -= float64(width / 4)
	} else {
		g.PanX += float64(width / 4)
		p.editor = nil
	}
	g.dirty = true
}

func (g *levelGenTool) refreshPreview() {
	p := &g.Preview
	if p.editor == nil {
		p.editor = level.New()
	} else if !p.stale {
		return
	}
	lv := &levelfmt.Level{Width: g.W, Height: g.H, TilesetName: p.editor.TilesetName, SourceFormat: "nw"}
	lv.EnsureLayer(0)
	for i, tile := range paintLevelGenTiles(g) {
		lv.SetTile(0, i%g.W, i/g.W, levelfmt.NWTile(tile))
	}
	p.editor.Level, p.stale = lv, false
	p.editor.Touch()
}

func (a *App) drawLevelGenPreview(c *ui.Context, r image.Rectangle) {
	g := &a.tool.levelGen
	p := &g.Preview
	g.refreshPreview()
	ui.MarkRect("levelgen.preview", r)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x26, G: 0x26, B: 0x26, A: 0xff})
	fit := math.Min(float64(r.Dx()-40)/float64(g.W*16), float64(r.Dy()-40)/float64(g.H*16))
	if fit <= 0 {
		return
	}
	place := func() (float64, image.Point) {
		z := fit * p.zoom
		return z, r.Min.Add(image.Pt((r.Dx()-level.Scaled(g.W*16, z))/2, (r.Dy()-level.Scaled(g.H*16, z))/2)).Add(p.pan)
	}
	if !g.ShowInfo && !g.ShowGenerate {
		info, register := p.area.Update(c.Gtx, r, pointer.CursorGrab)
		register()
		for steps := info.ScrollSteps; steps != 0; steps += sign(steps) {
			z, origin := place()
			p.zoom = math.Max(0.25, math.Min(32, p.zoom*math.Pow(1.25, float64(sign(steps)))))
			next, centered := place()
			at := info.ScrollAt.Add(r.Min)
			d := at.Sub(origin)
			p.pan = p.pan.Add(at.Sub(image.Pt(lgRound(float64(d.X)*next/z), lgRound(float64(d.Y)*next/z))).Sub(centered))
		}
		if info.Started || info.PanStarted {
			p.last = info.Origin
		}
		if info.Dragging || info.Released || info.Panning || info.PanReleased {
			p.pan, p.last = p.pan.Add(info.Position.Sub(p.last)), info.Position
		}
	}
	defer clip.Rect(r).Push(c.Ops()).Pop()
	z, origin := place()
	p.editor.DrawTiles(c.Ops(), r, origin, z, z >= 1)
	line := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x90}
	w, h := level.Scaled(g.W*16, z), level.Scaled(g.H*16, z)
	for x := 64; x < g.W; x += 64 {
		px := origin.X + level.Scaled(x*16, z)
		ui.Fill(c.Ops(), image.Rect(px, origin.Y, px+1, origin.Y+h), line)
	}
	for y := 64; y < g.H; y += 64 {
		py := origin.Y + level.Scaled(y*16, z)
		ui.Fill(c.Ops(), image.Rect(origin.X, py, origin.X+w, py+1), line)
	}
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c.Th.PanelDark)
}
