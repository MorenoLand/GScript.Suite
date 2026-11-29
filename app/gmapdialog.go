package app

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func (a *App) drawGmapDialog(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	h := 366
	if g := &a.tool.gmapGen; g.Terrain {
		h += 106
	}
	r := centered(window, 420, h).Add(a.tool.gmapGen.Offset)
	ui.MarkRect("gmap.dialog", r)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x25, G: 0x25, B: 0x25, A: 0xff})
	ui.Stroke(c.Ops(), r, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
	title := image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X-1, r.Min.Y+35)
	ui.MarkRect("gmap.title", title)
	ui.Fill(c.Ops(), title, color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(title.Min.X, title.Max.Y-1, title.Max.X, title.Max.Y), color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff})
	if img, err := assets.Image("icons/gmapgen.png"); err == nil {
		ui.DrawImage(c.Ops(), img, image.Rect(title.Min.X+15, title.Min.Y+8, title.Min.X+31, title.Min.Y+24), true)
	}
	c.TextMid(image.Rect(title.Min.X+39, title.Min.Y, title.Max.X-50, title.Max.Y), "Gmap Generator", 13, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignStart)
	drag, regDrag := a.area("gmTitle").Update(c.Gtx, title, pointer.CursorAllScroll)
	regDrag()
	if at := drag.Position.Add(title.Min); drag.Started {
		a.tool.gmapGen.grab = at.Sub(a.tool.gmapGen.Offset)
	} else if drag.Dragging {
		a.tool.gmapGen.Offset = at.Sub(a.tool.gmapGen.grab)
		c.Gtx.Execute(op.InvalidateCmd{})
	}
	if info, reg := a.area("gmX").Update(c.Gtx, image.Rect(title.Max.X-40, title.Min.Y+6, title.Max.X-12, title.Min.Y+27), pointer.CursorPointer); info.Clicked {
		a.showGmap = false
		reg()
	} else {
		reg()
		ui.Fill(c.Ops(), image.Rect(title.Max.X-40, title.Min.Y+6, title.Max.X-12, title.Min.Y+27), color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
		ui.DrawIcon(c.Ops(), a.icon("times", color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}), image.Rect(title.Max.X-35, title.Min.Y+10, title.Max.X-23, title.Min.Y+22))
	}

	g := &a.tool.gmapGen
	if !g.ready {
		*g = gmapGenTool{W: "2", H: "2", CX: "1", CY: "1", Tileset: "picso.png", Seed: "1", Height: "4", Chaos: "0.6", LevH: "0", LevChaos: "0.6", Numbered: true, Terrain: g.Terrain, Offset: g.Offset, grab: g.grab, ready: true}
	}
	bx := r.Min.X + 15
	by := r.Min.Y + 49
	label := func(x, y int, text string) {
		c.Text(image.Rect(x, y, x+200, y+18), text, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
	}
	inputBox := func(id string, rect image.Rectangle, value, hint string) string {
		ui.MarkRect(id, rect)
		ui.Fill(c.Ops(), rect, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff})
		ui.Stroke(c.Ops(), rect, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
		v, _ := c.Input(a.input(id), image.Rect(rect.Min.X+1, rect.Min.Y+1, rect.Max.X-1, rect.Max.Y-1), value, hint)
		return v
	}
	check := func(id string, rect image.Rectangle, text string, v *bool) {
		ui.MarkRect(id, rect)
		box := image.Rect(rect.Min.X, rect.Min.Y+(rect.Dy()-13)/2, rect.Min.X+13, rect.Min.Y+(rect.Dy()-13)/2+13)
		if *v {
			ui.Fill(c.Ops(), box, color.NRGBA{R: 0x00, G: 0x75, B: 0xff, A: 0xff})
			ui.CheckMark(c.Ops(), box, iconWhite)
		} else {
			ui.Fill(c.Ops(), box, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff})
			ui.Stroke(c.Ops(), box, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff})
		}
		c.TextMid(image.Rect(box.Max.X+6, rect.Min.Y, rect.Max.X, rect.Max.Y), text, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
		info, reg := a.area(id).Update(c.Gtx, rect, pointer.CursorPointer)
		reg()
		if info.Clicked {
			*v = !*v
		}
	}
	radio := func(id string, rect image.Rectangle, text string, v *bool) {
		ui.MarkRect(id, rect)
		box := image.Rect(rect.Min.X, rect.Min.Y+(rect.Dy()-13)/2, rect.Min.X+13, rect.Min.Y+(rect.Dy()-13)/2+13)
		ring, blue := color.NRGBA{R: 0x76, G: 0x76, B: 0x76, A: 0xff}, color.NRGBA{R: 0x00, G: 0x75, B: 0xff, A: 0xff}
		if *v {
			ring = blue
		}
		paint.FillShape(c.Ops(), ring, clip.Ellipse(box).Op(c.Ops()))
		paint.FillShape(c.Ops(), iconWhite, clip.Ellipse(box.Inset(1)).Op(c.Ops()))
		if *v {
			paint.FillShape(c.Ops(), blue, clip.Ellipse(box.Inset(3)).Op(c.Ops()))
		}
		c.TextMid(image.Rect(box.Max.X+6, rect.Min.Y, rect.Max.X, rect.Max.Y), text, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
		info, reg := a.area(id).Update(c.Gtx, rect, pointer.CursorPointer)
		reg()
		if info.Clicked {
			*v = true
		}
	}
	numberField := func(id string, rect image.Rectangle, v *string, step, low float64) {
		ui.MarkRect(id, rect)
		ui.Fill(c.Ops(), rect, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff})
		ui.Stroke(c.Ops(), rect, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
		if txt, _ := c.Input(a.input(id), image.Rect(rect.Min.X+1, rect.Min.Y+1, rect.Max.X-18, rect.Max.Y-1), *v, ""); txt != *v {
			*v = txt
		}
		spin := func(delta float64) {
			n, _ := strconv.ParseFloat(strings.TrimSpace(*v), 64)
			*v = strconv.FormatFloat(math.Round(max(low, n+delta)*1000)/1000, 'f', -1, 64)
		}
		up, reg := a.area(id+"Up").Update(c.Gtx, image.Rect(rect.Max.X-16, rect.Min.Y+1, rect.Max.X-1, rect.Min.Y+rect.Dy()/2), pointer.CursorPointer)
		reg()
		dn, reg2 := a.area(id+"Down").Update(c.Gtx, image.Rect(rect.Max.X-16, rect.Min.Y+rect.Dy()/2, rect.Max.X-1, rect.Max.Y-1), pointer.CursorPointer)
		reg2()
		c.TextMid(image.Rect(rect.Max.X-17, rect.Min.Y, rect.Max.X-2, rect.Min.Y+rect.Dy()/2), "\u25b2", 9, color.NRGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 0xff}, ui.AlignCenter)
		c.TextMid(image.Rect(rect.Max.X-17, rect.Min.Y+rect.Dy()/2, rect.Max.X-2, rect.Max.Y), "\u25bc", 9, color.NRGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 0xff}, ui.AlignCenter)
		if up.Clicked {
			spin(step)
		}
		if dn.Clicked {
			spin(-step)
		}
	}

	// Row 1: prefix and tileset.
	label(bx, by, "Prefix")
	label(bx+264, by, "Tileset")
	if v := inputBox("gmPrefix", image.Rect(bx, by+21, bx+252, by+43), g.Name, "mymap"); v != g.Name {
		g.Name = v
	}
	if v := inputBox("gmTileset", image.Rect(bx+264, by+21, bx+264+120, by+43), g.Tileset, "picso.png"); v != g.Tileset {
		g.Tileset = v
	}
	// Row 2: width/height/center.
	row2 := by + 53
	cellW := 88
	gap := 12
	cols := []struct {
		label string
		id    string
		v     *string
	}{{"Width", "gmW", &g.W}, {"Height", "gmH", &g.H}, {"Center X", "gmCX", &g.CX}, {"Center Y", "gmCY", &g.CY}}
	for i, col := range cols {
		x := bx + i*(cellW+gap)
		label(x, row2, col.label)
		numberField(col.id, image.Rect(x, row2+21, x+80, row2+43), col.v, 1, 1)
	}
	// Row 3: links/terrain.
	row3 := row2 + 53
	check("gmLinks", image.Rect(bx, row3, bx+160, row3+18), "Add level links", &g.Links)
	check("gmTerrain", image.Rect(bx+120, row3, bx+300, row3+18), "Terrain", &g.Terrain)
	if g.Terrain {
		field := func(column, line int, text, id string, v *string, step float64) {
			x, y := bx+column*132, row3+28+line*53
			label(x, y, text)
			numberField(id, image.Rect(x, y+21, x+90, y+43), v, step, -1e12)
		}
		field(0, 0, "Seed", "gmSeed", &g.Seed, 1)
		field(1, 0, "Map height", "gmHeight", &g.Height, 0.1)
		field(2, 0, "Chaos", "gmChaos", &g.Chaos, 0.05)
		field(0, 1, "Level height", "gmLevHeight", &g.LevH, 0.1)
		field(1, 1, "Level chaos", "gmLevChaos", &g.LevChaos, 0.05)
		row3 += 106
	}
	// Row 4: format.
	row4 := row3 + 28
	radio("gmNumbered", image.Rect(bx, row4, bx+150, row4+18), "Numbered (00-01)", &g.Numbered)
	lettered := !g.Numbered
	radio("gmLettered", image.Rect(bx+164, row4, bx+330, row4+18), "Lettered (aa-aa)", &lettered)
	if lettered {
		g.Numbered = false
	}
	// Row 5: template.
	row5 := row4 + 28
	label(bx, row5, "Template .nw (optional)")
	templateR := image.Rect(bx, row5+21, bx+242, row5+43)
	ui.MarkRect("gmTemplate", templateR)
	ui.Fill(c.Ops(), templateR, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff})
	ui.Stroke(c.Ops(), templateR, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
	templateText := g.TemplateName
	if templateText == "" {
		templateText = "no template"
	}
	c.TextMid(templateR.Inset(6), templateText, 12, color.NRGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff}, ui.AlignStart)
	btn := func(id string, rect image.Rectangle, text string) bool {
		ui.MarkRect(id, rect)
		info, reg := a.area(id).Update(c.Gtx, rect, pointer.CursorPointer)
		fill := color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff}
		if info.Hover {
			fill = color.NRGBA{R: 0x4a, G: 0x4a, B: 0x4a, A: 0xff}
		}
		ui.Fill(c.Ops(), rect, fill)
		ui.Stroke(c.Ops(), rect, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
		c.TextMid(rect, text, 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignCenter)
		reg()
		return info.Clicked
	}
	if btn("gmBrowse", image.Rect(bx+248, row5+21, bx+322, row5+43), "Browse") {
		a.chooseGmapTemplate()
	}
	if btn("gmClear", image.Rect(bx+328, row5+21, bx+390, row5+43), "Clear") {
		g.Template, g.TemplateName = "", ""
	}
	// Row 6: open after generating.
	row6 := row5 + 57
	check("gmOpenAfter", image.Rect(bx, row6, bx+300, row6+18), "Open in editor after generating", &g.OpenAfter)
	// Footer.
	statusColor := color.NRGBA{R: 0x66, G: 0xcc, B: 0x66, A: 0xff}
	if g.Failed {
		statusColor = color.NRGBA{R: 0xff, G: 0x66, B: 0x66, A: 0xff}
	} else if g.Status == "Generating..." {
		statusColor = color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}
	}
	c.Text(image.Rect(bx, row6+28, r.Max.X-15, row6+46), g.Status, 12, statusColor, ui.AlignStart)
	footerY := row6 + 61
	ui.Fill(c.Ops(), image.Rect(bx, footerY-10, r.Max.X-15, footerY-9), color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff})
	if btn("gmGenerate", image.Rect(bx+237, footerY, bx+320, footerY+22), "Generate") {
		a.generateGmap(g)
	}
	if btn("gmCancel", image.Rect(bx+328, footerY, bx+390, footerY+22), "Close") {
		a.showGmap = false
	}
	_ = image.Pt(0, 0)
}
