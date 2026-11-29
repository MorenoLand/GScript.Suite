package app

import (
	"image"
	"image/color"

	"gioui.org/io/pointer"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var levelGenDocRows = [][2]string{
	{"Grass", "Normal grass"},
	{"Trees", "Forest"},
	{"Water", "Sea and rivers"},
	{"Mountains", "Mountains"},
	{"Flowers", "Flowers"},
	{"Sand", "Sand"},
	{"Sand stones", "Small sand stones"},
	{"Big sand", "Big Sand Stone"},
	{"Swamp", "Swamp"},
	{"Bushes", "Bushes"},
	{"Puddle", "Puddle"},
	{"Puddle stone", "Puddle stone"},
}

const (
	lgDocPara1 = "Draw a small color map and generate a Graal world outline from it. Each pixel is interpreted as terrain, then expanded into aligned .nw levels and a .gmap by the generator."
	lgDocPara2 = "Use image sizes from 8x8 to 128x128. A 64x64 map is one level, 128x64 is two levels wide, and so on."
	lgDocPara3 = "Generated output includes linked levels named from the selected prefix and a matching .gmap. Offline maps can be loaded with if (created) loadmap worldname; or via loadgmaps.txt."
	lgDocPara4 = "Running generation over existing levels adds terrain on top of them instead of replacing the whole level, so multiple passes can layer trees, bushes, sand, and mountains."
)

func (a *App) drawLevelGenInfo(c *ui.Context, window image.Rectangle) {
	g := &a.tool.levelGen
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	a.modalBlockOnly(c, window)
	lineH, pad := dp(18), dp(14)
	cardW := min(dp(760), window.Dx()*92/100)
	textW := cardW - dp(2) - pad*2 - dp(10)
	if textW < dp(80) {
		textW = dp(80)
	}
	docImg := func(name string) (image.Image, image.Point) {
		img, err := assets.Image("images/" + name)
		if err != nil {
			return nil, image.Point{}
		}
		b := img.Bounds()
		w, h := dp(b.Dx()), dp(b.Dy())
		if w > textW {
			h, w = h*textW/max(1, w), textW
		}
		return img, image.Pt(w, h)
	}
	img1, sz1 := docImg("levelgendoc1.png")
	img2, sz2 := docImg("levelgendoc2.png")
	imgBlock := func(sz image.Point) int {
		if sz.X == 0 {
			return 0
		}
		return sz.Y + dp(2) + dp(4)
	}
	linesH := func(s string) int { return len(c.Fonts.Wrap(c.Gtx, s, unit.Sp(12), c.Metrics.FontName, textW)) * lineH }
	tableH := len(levelGenDocRows) * dp(24)
	contentHD := linesH(lgDocPara1) + dp(12) + imgBlock(sz1) + dp(12) + linesH(lgDocPara2) + dp(12) + tableH + dp(12) + linesH(lgDocPara3) + dp(12) + imgBlock(sz2) + dp(12) + linesH(lgDocPara4) + pad*2
	maxBodyH := a.winH*82/100 - dp(43)
	if maxBodyH < dp(120) {
		maxBodyH = dp(120)
	}
	bodyH := min(contentHD, maxBodyH)
	cardH := dp(43) + bodyH
	x0 := window.Min.X + (window.Dx()-cardW)/2
	y0 := window.Min.Y + (window.Dy()-cardH)/2
	card := image.Rect(x0, y0, x0+cardW, y0+cardH)
	ui.MarkRect("levelgen.info.card", card)
	ui.Fill(c.Ops(), card, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
	ui.Stroke(c.Ops(), card, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
	head := image.Rect(card.Min.X+1, card.Min.Y+1, card.Max.X-1, card.Min.Y+1+dp(41))
	ui.MarkRect("levelgen.info.header", head)
	ui.Fill(c.Ops(), head, color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(head.Min.X, head.Max.Y-1, head.Max.X, head.Max.Y), color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff})
	title := image.Rect(head.Min.X+dp(12), head.Min.Y, head.Max.X-dp(80), head.Max.Y-dp(1))
	ui.MarkRect("levelgen.info.title", title)
	c.TextMid(title, "Level Generator Info", 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignStart)
	closeR := image.Rect(head.Max.X-dp(66), head.Min.Y+dp(8), head.Max.X-dp(12), head.Min.Y+dp(32))
	ui.MarkRect("levelgen.info.close", closeR)
	if c.Button(a.bs("lgInfoClose"), closeR, "Close", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: dp(10)}) {
		g.ShowInfo = false
	}
	body := image.Rect(card.Min.X+1, head.Max.Y, card.Max.X-1, card.Max.Y-1)
	ui.MarkRect("levelgen.info.body", body)
	scrollMax := max(0, contentHD-bodyH)
	g.InfoScroll = clamp(g.InfoScroll, 0, scrollMax)
	info, reg := a.area("lgInfoScroll").Update(c.Gtx, body, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		g.InfoScroll = clamp(g.InfoScroll-int(info.Scroll.Y)*dp(53), 0, scrollMax)
	}
	defer clip.Rect(body).Push(c.Ops()).Pop()
	x := body.Min.X + pad
	y := body.Min.Y + pad - g.InfoScroll
	ui.MarkRect("levelgen.info.content", image.Rect(x, y, x+textW, y+contentHD-pad*2))
	drawPara := func(s string, y int) int {
		for i, line := range c.Fonts.Wrap(c.Gtx, s, unit.Sp(12), c.Metrics.FontName, textW) {
			c.Text(image.Rect(x, y+i*lineH, x+textW, y+(i+1)*lineH+dp(2)), line, 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignStart)
		}
		return y + linesH(s)
	}
	drawImg := func(img image.Image, sz image.Point, y int, mark string) int {
		if img == nil || sz.X == 0 {
			return y
		}
		ir := image.Rect(x+(textW-sz.X)/2, y, x+(textW-sz.X)/2+sz.X+dp(2), y+sz.Y+dp(2))
		ui.MarkRect(mark, ir)
		ui.Fill(c.Ops(), ir, color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xff})
		ui.DrawImage(c.Ops(), img, image.Rect(ir.Min.X+dp(1), ir.Min.Y+dp(1), ir.Max.X-dp(1), ir.Max.Y-dp(1)), false)
		return y + sz.Y + dp(2) + dp(4) + dp(12)
	}
	y = drawPara(lgDocPara1, y) + dp(12)
	y = drawImg(img1, sz1, y, "levelgen.info.image1")
	y = drawPara(lgDocPara2, y) + dp(12)
	ui.MarkRect("levelgen.info.table", image.Rect(x, y, x+textW, y+tableH))
	nameW := textW * 202 / 489
	for i, row := range levelGenDocRows {
		ry := y + i*dp(24)
		c.TextMid(image.Rect(x, ry, x+nameW-dp(8), ry+dp(24)), row[0], 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
		sw := image.Rect(x+nameW, ry+dp(4), x+nameW+dp(28), ry+dp(20))
		ui.Fill(c.Ops(), sw, paletteColor(i))
		ui.Stroke(c.Ops(), sw, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff})
		c.TextMid(image.Rect(x+nameW+dp(34), ry, x+textW, ry+dp(24)), row[1], 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignStart)
	}
	y += tableH + dp(12)
	y = drawPara(lgDocPara3, y) + dp(12)
	y = drawImg(img2, sz2, y, "levelgen.info.image2")
	drawPara(lgDocPara4, y)
	a.scrollBar(c, "lgInfoBar", body, &g.InfoScroll, contentHD)
}
