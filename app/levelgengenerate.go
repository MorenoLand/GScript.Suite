package app

import (
	"fmt"
	"image"
	"image/color"
	"runtime"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func levelGenGenStatus(g *levelGenTool, desktop bool) string {
	s := fmt.Sprintf("%d x %d map: %d x %d levels", g.W, g.H, (g.W+63)/64, (g.H+63)/64)
	if !desktop {
		s += " - downloads as a ZIP."
	}
	return s
}

func (a *App) openLevelGenGenerate(g *levelGenTool) {
	g.ShowGenerate = true
	g.ShowInfo = false
	if strings.TrimSpace(g.Prefix) == "" {
		g.Prefix = "myworld_"
	}
	g.GenStatus = levelGenGenStatus(g, runtime.GOOS != "js")
}

func (a *App) drawLevelGenGenerate(c *ui.Context, window image.Rectangle, desktop bool) {
	g := &a.tool.levelGen
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	a.modalBlockOnly(c, window)
	cardW := min(dp(520), window.Dx()*92/100)
	pad, gap := dp(12), dp(10)
	rowH := dp(36)
	bodyH := pad*2 + rowH + gap + rowH + gap + dp(18) + gap + dp(18) + gap + dp(24)
	if !desktop {
		bodyH -= rowH + gap
	}
	cardH := dp(43) + bodyH
	x0 := window.Min.X + (window.Dx()-cardW)/2
	y0 := window.Min.Y + (window.Dy()-cardH)/2
	card := image.Rect(x0, y0, x0+cardW, y0+cardH)
	ui.MarkRect("levelgen.gen.card", card)
	ui.Fill(c.Ops(), card, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
	ui.Stroke(c.Ops(), card, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
	head := image.Rect(card.Min.X+1, card.Min.Y+1, card.Max.X-1, card.Min.Y+1+dp(41))
	ui.MarkRect("levelgen.gen.header", head)
	ui.Fill(c.Ops(), head, color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(head.Min.X, head.Max.Y-1, head.Max.X, head.Max.Y), color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff})
	title := image.Rect(head.Min.X+dp(12), head.Min.Y, head.Max.X-dp(80), head.Max.Y-dp(1))
	ui.MarkRect("levelgen.gen.title", title)
	c.TextMid(title, "Generate World", 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignStart)
	closeR := image.Rect(head.Max.X-dp(66), head.Min.Y+dp(8), head.Max.X-dp(12), head.Min.Y+dp(32))
	ui.MarkRect("levelgen.gen.close", closeR)
	if c.Button(a.bs("lgGenClose"), closeR, "Close", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: dp(10)}) {
		g.ShowGenerate = false
	}
	body := image.Rect(card.Min.X+1, head.Max.Y, card.Max.X-1, card.Max.Y-1)
	ui.MarkRect("levelgen.gen.body", body)
	cx := body.Min.X + pad
	cw := body.Dx() - pad*2
	label := func(y int, text string) {
		c.TextMid(image.Rect(cx, y, cx+dp(92), y+rowH), text, 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignStart)
	}
	inputBox := func(id string, rect image.Rectangle, value string) string {
		ui.MarkRect(id, rect)
		ui.Fill(c.Ops(), rect, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff})
		ui.Stroke(c.Ops(), rect, 1, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 0xff})
		v, _ := c.Input(a.input(id), image.Rect(rect.Min.X+1, rect.Min.Y+1, rect.Max.X-1, rect.Max.Y-1), value, "")
		return v
	}
	y := body.Min.Y + pad
	if desktop {
		label(y, "Output folder:")
		browseW := dp(60)
		out := image.Rect(cx+dp(98), y+dp(3), cx+cw-dp(6)-browseW, y+dp(3)+dp(30))
		if v := inputBox("lgGenOutput", out, g.OutputDir); v != g.OutputDir {
			g.OutputDir = v
		}
		browse := image.Rect(out.Max.X+dp(6), y+dp(6), out.Max.X+dp(6)+browseW, y+dp(6)+dp(24))
		if c.Button(a.bs("lgGenBrowse"), browse, "Browse", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: dp(8)}) {
			if a.explorer != nil && runtime.GOOS != "js" {
				ex := a.explorer
				go func() {
					dir, err := ex.ChooseFolder()
					if err == nil && dir != "" {
						a.queueUI(func() {
							g.OutputDir = dir
							if a.win != nil {
								a.win.Invalidate()
							}
						})
					}
				}()
			}
		}
		y += rowH + gap
	}
	label(y, "Filename prefix:")
	pre := image.Rect(cx+dp(98), y+dp(3), cx+cw, y+dp(3)+dp(30))
	if v := inputBox("lgGenPrefix", pre, g.Prefix); v != g.Prefix {
		g.Prefix = v
	}
	y += rowH + gap
	links := image.Rect(cx, y, cx+cw, y+dp(18))
	ui.MarkRect("levelgen.gen.links", links)
	box := image.Rect(cx, y+dp(2), cx+dp(13), y+dp(15))
	if g.Links {
		ui.Fill(c.Ops(), box, color.NRGBA{R: 0x00, G: 0x75, B: 0xff, A: 0xff})
		ui.CheckMark(c.Ops(), box, iconWhite)
	} else {
		ui.Fill(c.Ops(), box, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff})
		ui.Stroke(c.Ops(), box, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff})
	}
	c.TextMid(image.Rect(box.Max.X+dp(6), y, cx+cw, y+dp(18)), "Create level links", 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}, ui.AlignStart)
	info, reg := a.area("lgGenLinks").Update(c.Gtx, links, pointer.CursorPointer)
	reg()
	if info.Clicked {
		g.Links = !g.Links
	}
	y += dp(18) + gap
	status := image.Rect(cx, y, cx+cw, y+dp(18))
	ui.MarkRect("levelgen.gen.status", status)
	c.TextMid(status, g.GenStatus, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
	y += dp(18) + gap
	label2 := "Generate World"
	if !desktop {
		label2 = "Download World ZIP"
	}
	bw := c.Fonts.Measure(c.Gtx, label2, 12, c.Metrics.FontName, 1<<20, ui.AlignStart).X + dp(20)
	if bw < dp(135) && !desktop {
		bw = dp(135)
	}
	confirm := image.Rect(cx+cw-bw, y, cx+cw, y+dp(24))
	ui.MarkRect("levelgen.gen.confirm", confirm)
	if c.Button(a.bs("lgGenConfirm"), confirm, label2, ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: dp(10)}) {
		a.runLevelGenGenerate(g, desktop)
	}
}

func (a *App) runLevelGenGenerate(g *levelGenTool, desktop bool) {
	prefix := strings.TrimSpace(g.Prefix)
	output := strings.TrimSpace(g.OutputDir)
	if g.W%64 != 0 || g.H%64 != 0 {
		g.GenStatus = "Map width and height must both be multiples of 64."
		return
	}
	if desktop && (prefix == "" || output == "") {
		g.GenStatus = "Choose an output folder and filename prefix."
		return
	}
	if prefix == "" {
		g.GenStatus = "Enter a filename prefix."
		return
	}
	g.GenStatus = "Generating world..."
	files, gmapName, err := buildLevelGenFiles(g, prefix, g.Links)
	if err != nil {
		g.GenStatus = "Could not generate world: " + err.Error()
		return
	}
	n := (g.W / 64) * (g.H / 64)
	plural := "s"
	if n == 1 {
		plural = ""
	}
	if desktop {
		if err := writeLevelGenFiles(output, files); err != nil {
			g.GenStatus = "Could not generate world: " + err.Error()
			return
		}
		g.GenStatus = fmt.Sprintf("Generated %d level%s and %s.gmap.", n, plural, gmapName)
		return
	}
	data, err := levelGenZip(files)
	if err != nil {
		g.GenStatus = "Could not generate world: " + err.Error()
		return
	}
	downloadFile(gmapName+".zip", data)
	g.GenStatus = fmt.Sprintf("Downloaded %s.zip with %d level%s.", gmapName, n, plural)
}
