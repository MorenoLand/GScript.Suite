package app

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"runtime"
	"sort"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"github.com/oligo/gvcode"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/script"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type toolState struct {
	levelGen levelGenTool
	gmapGen  gmapGenTool
	setshape setshapeTool
	beautify beautifyTool
	particle particleTool
}

type levelGenTool struct {
	W, H         int
	Grid         []lgRGB
	ZoomLevel    int
	Zoom         float64
	PanX, PanY   float64
	Brush        int
	undo, redo   []lgSnapshot
	painting     bool
	panning      bool
	panStart     image.Point
	panStartX    float64
	panStartY    float64
	bitmap       paint.ImageOp
	stale, dirty bool
	hover        bool
	hoverAt      image.Point
	Area         ui.PointerArea
	ShowGrid     bool
	FillTool     bool
	ShowInfo     bool
	InfoScroll   int
	ShowGenerate bool
	OutputDir    string
	Prefix       string
	Links        bool
	GenStatus    string
	Preview      lgPreview
}

type gmapGenTool struct {
	W, H, CX, CY                   string
	Seed, Name, Tileset            string
	Height, Chaos, LevH, LevChaos  string
	Links, Terrain, Numbered       bool
	Template, TemplateName, Status string
	OpenAfter, Failed, ready       bool
	Offset, grab                   image.Point
}

type setshapeTool struct {
	W, H            int
	Zoom            float64
	Tiles           []int
	Selected        int
	Pencil          bool
	ShowGrid        bool
	Area            ui.PointerArea
	Background      image.Image
	imported        image.Image
	BGName          string
	ShowOutput      bool
	ShowImport      bool
	ShowSetimg      bool
	CutMode         bool
	Output          string
	ImportText      widget.Editor
	ImportInit      bool
	SelStart        image.Point
	SelEnd          image.Point
	Selecting       bool
	PanX, PanY      int
	Indent          int
	GS1             bool
	IndentSlider    ui.SliderState
	SelX, SelY      float64
	SelW, SelH      float64
	SelActive       bool
	SelMode         int
	SelDX, SelDY    float64
	SelEX, SelEY    float64
	SelHandle       int
	SelStartX       float64
	SelStartY       float64
	SelStartW       float64
	SelStartH       float64
	Snap            bool
	ShowSetimgName  bool
	SetimgText      string
	SetimgNameInput ui.InputState
	History         []setshapeHist
	HistoryIdx      int
	HistoryInit     bool
}

type setshapeHist struct {
	W, H  int
	Tiles []int
}

type beautifyTool struct {
	Input          *gvcode.Editor
	Output         *gvcode.Editor
	assist         *scriptAssist
	Area           ui.PointerArea
	init           bool
	StripComments  bool
	StripSpaces    bool
	EnableBeautify bool
	IndentMode     int
	Language       int
}

func newLevelGen() levelGenTool {
	g := levelGenTool{W: 32, H: 32, ZoomLevel: 3, Zoom: 1, PanX: 20, PanY: 20, ShowGrid: true, Links: true, Prefix: "myworld_", stale: true}
	g.Grid = lgFilled(g.W*g.H, lgPaletteRGB(0))
	return g
}

func paletteTiles(n int) []int {
	ed, err := level.OpenBundled("onlinestartlocal.nw")
	if err != nil {
		return []int{0, 1, 2, 3, 4, 5, 6, 7}
	}
	counts := map[int]int{}
	for _, t := range ed.Level.Layers[0].Tiles {
		if t >= 0 {
			counts[t]++
		}
	}
	type kv struct{ k, v int }
	var all []kv
	for k, v := range counts {
		all = append(all, kv{k, v})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].v > all[j].v })
	out := make([]int, 0, n)
	for i := 0; i < n && i < len(all); i++ {
		out = append(out, all[i].k)
	}
	for len(out) < n {
		out = append(out, 0)
	}
	return out
}

func (a *App) drawLevelGen(c *ui.Context, r image.Rectangle) {
	g := &a.tool.levelGen
	if g.W == 0 {
		*g = newLevelGen()
		g.applySession(a.readLevelGenStore())
		a.syncLevelGenSize(g)
	}
	canvas := image.Rect(r.Min.X, r.Min.Y+88, r.Max.X, r.Max.Y)
	focus := func() { c.Gtx.Execute(key.FocusCmd{Tag: a}) }
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
	top := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+47)
	ui.Fill(c.Ops(), top, c.Th.Panel)
	ui.Fill(c.Ops(), image.Rect(top.Min.X, top.Max.Y-1, top.Max.X, top.Max.Y), c.Th.PanelDark)
	x := top.Min.X + 8
	y := top.Min.Y + 6
	ui.MarkRect("levelgen.root", r)
	c.TextMid(image.Rect(x, y, x+60, y+24), "Map size:", 12, c.Th.Text, ui.AlignStart)
	spin := func(id string, sx int, v int) {
		r0 := image.Rect(sx, y+2, sx+48, y+22)
		ui.MarkRect("levelgen:"+id, r0)
		ui.Fill(c.Ops(), r0, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff})
		ui.Stroke(c.Ops(), r0, 1, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 0xff})
		st := a.input(id)
		c.InputSized(st, image.Rect(r0.Min.X+2, r0.Min.Y, r0.Max.X-14, r0.Max.Y), fmt.Sprint(v), "", 12, 3)
		upR := image.Rect(r0.Max.X-14, r0.Min.Y, r0.Max.X, r0.Min.Y+10)
		dnR := image.Rect(r0.Max.X-14, r0.Min.Y+10, r0.Max.X, r0.Max.Y)
		ui.MarkRect("levelgen:"+id+"Up", upR)
		ui.MarkRect("levelgen:"+id+"Down", dnR)
		up, reg := a.area(id+"Up").Update(c.Gtx, upR, pointer.CursorPointer)
		reg()
		dn, reg2 := a.area(id+"Down").Update(c.Gtx, dnR, pointer.CursorPointer)
		reg2()
		c.TextMid(upR, "\u25b2", 8, c.Th.Text, ui.AlignCenter)
		c.TextMid(dnR, "\u25bc", 8, c.Th.Text, ui.AlignCenter)
		if up.Clicked {
			st.SetText(fmt.Sprint(clamp(lgSize(st.Editor.Text())+1, 8, 128)))
			focus()
		}
		if dn.Clicked {
			st.SetText(fmt.Sprint(clamp(lgSize(st.Editor.Text())-1, 8, 128)))
			focus()
		}
	}
	spin("lgW", top.Min.X+70, g.W)
	c.TextMid(image.Rect(top.Min.X+122, y, top.Min.X+136, y+24), "x", 12, c.Th.Text, ui.AlignCenter)
	spin("lgH", top.Min.X+138, g.H)
	x = top.Min.X + 195
	btn := func(id, label string, w int) bool {
		br := image.Rect(x, y, x+w, y+24)
		ui.MarkRect("levelgen:"+id, br)
		ok := c.Button(a.bs(id), br, label, ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 8})
		x += w + 6
		if ok {
			focus()
		}
		return ok
	}
	if btn("lgNew", "New grid", 73) {
		a.newLevelGenGrid(g)
	}
	if btn("lgExample", "Example", 69) {
		a.loadLevelGenExample()
	}
	if btn("lgLoad", "Load map...", 86) {
		a.chooseLevelGenImage()
	}
	if btn("lgSave", "Save map...", 87) {
		a.saveLevelGenImage(g)
	}
	if btn("lgGenerate", "Generate World", 111) {
		a.openLevelGenGenerate(g)
	}
	opacity := float32(1)
	if !g.ShowGrid {
		opacity = 0.55
	}
	ui.WithOpacity(c.Ops(), opacity, func() {
		if btn("lgGrid", "Grid", 47) {
			g.ShowGrid, g.dirty = !g.ShowGrid, true
		}
	})
	if c.Button(a.bs("lgPreview"), image.Rect(x, y, x+66, y+24), "Preview", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 8, Active: g.Preview.Show, ActiveFill: color.NRGBA{R: 0x41, G: 0x69, B: 0xa8, A: 0xff}}) {
		g.togglePreview(canvas.Dx())
		focus()
	}
	ui.MarkRect("levelgen:lgPreview", image.Rect(x, y, x+66, y+24))
	x += 72
	if btn("lgInfo", "Info", 44) {
		g.ShowInfo = true
		g.ShowGenerate = false
	}
	// Right side status and zoom at the fixed live offsets.
	levels := fmt.Sprintf("Levels: %d x %d", (g.W+63)/64, (g.H+63)/64)
	ui.MarkRect("levelgen:levels", image.Rect(top.Min.X+844, y, top.Min.X+917, y+24))
	c.TextMid(image.Rect(top.Min.X+844, y, top.Min.X+944, y+24), levels, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
	zout := image.Rect(top.Min.X+923, y, top.Min.X+986, y+24)
	zin := image.Rect(top.Min.X+992, y, top.Min.X+1056, y+24)
	ui.MarkRect("levelgen:lgZoomOut", zout)
	ui.MarkRect("levelgen:lgZoomIn", zin)
	if c.Button(a.bs("lgZoomOut"), zout, "Zoom -", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 6}) {
		g.stepZoom(-1, float64(canvas.Dx())/2, float64(canvas.Dy())/2)
		focus()
	}
	if c.Button(a.bs("lgZoomIn"), zin, "Zoom +", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 6}) {
		g.stepZoom(1, float64(canvas.Dx())/2, float64(canvas.Dy())/2)
		focus()
	}
	zlabel := fmt.Sprintf("Zoom: %d%%", lgRound(g.Zoom*100))
	c.TextMid(image.Rect(top.Min.X+1062, y, top.Min.X+1162, y+24), zlabel, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)

	palRow := image.Rect(r.Min.X, top.Max.Y, r.Max.X, top.Max.Y+41)
	ui.Fill(c.Ops(), palRow, color.NRGBA{R: 0x25, G: 0x25, B: 0x25, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(palRow.Min.X, palRow.Max.Y-1, palRow.Max.X, palRow.Max.Y), c.Th.PanelDark)
	ui.MarkRect("levelgen.palette", palRow)
	px := palRow.Min.X + 12
	c.TextMid(image.Rect(px, palRow.Min.Y, px+52, palRow.Max.Y), "Palette", 12, c.Th.Text, ui.AlignStart)
	px += 50
	for i := range 12 {
		pr := image.Rect(px, palRow.Min.Y+8, px+28, palRow.Min.Y+32)
		ui.MarkRect(fmt.Sprintf("lgpal:%d", i), pr)
		ui.Fill(c.Ops(), pr, paletteColor(i))
		if i == g.Brush {
			ui.Stroke(c.Ops(), pr, 2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		} else {
			ui.Stroke(c.Ops(), pr, 2, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff})
		}
		ui.Stroke(c.Ops(), pr.Inset(2), 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff})
		info, reg := a.area(fmt.Sprintf("lgpal:%d", i)).Update(c.Gtx, pr, pointer.CursorPointer)
		if info.Clicked {
			g.Brush, g.dirty = i, true
			focus()
		}
		reg()
		px += 32
	}
	px += 4
	ui.Fill(c.Ops(), image.Rect(px, palRow.Min.Y+9, px+1, palRow.Max.Y-9), c.Th.PanelDark)
	px += 8
	active := color.NRGBA{R: 0x41, G: 0x69, B: 0xa8, A: 0xff}
	if c.Button(a.bs("lgDraw"), image.Rect(px, palRow.Min.Y+8, px+28, palRow.Min.Y+32), "", ui.ButtonOptions{Kind: ui.ButtonSmall, Icon: a.icon("pencil", c.Th.Text), IconSize: 12, Active: !g.FillTool, ActiveFill: active}) {
		g.FillTool, g.dirty = false, true
		focus()
	}
	px += 36
	if c.Button(a.bs("lgFill"), image.Rect(px, palRow.Min.Y+8, px+28, palRow.Min.Y+32), "", ui.ButtonOptions{Kind: ui.ButtonSmall, Icon: a.icon("fill", c.Th.Text), IconSize: 12, Active: g.FillTool, ActiveFill: active}) {
		g.FillTool, g.dirty = true, true
		focus()
	}

	ui.MarkRect("levelgen.canvas", canvas)
	ui.Fill(c.Ops(), canvas, color.NRGBA{R: 0x32, G: 0x32, B: 0x32, A: 0xff})
	board := canvas
	if g.Preview.Show {
		board.Max.X = canvas.Min.X + canvas.Dx()/2
	}
	a.levelGenInput(c, board)
	g.draw(c.Ops(), board)
	if g.Preview.Show {
		a.drawLevelGenPreview(c, image.Rect(board.Max.X, canvas.Min.Y, canvas.Max.X, canvas.Max.Y))
	}
	if g.dirty && !g.painting && !g.panning {
		a.saveLevelGenSession()
	}
	if g.ShowInfo {
		a.drawLevelGenInfo(c, r)
	}
	if g.ShowGenerate {
		a.drawLevelGenGenerate(c, r, runtime.GOOS != "js")
	}
}

func paletteColor(i int) color.NRGBA {
	cols := []color.NRGBA{
		{R: 24, G: 140, B: 24, A: 255},
		{R: 181, G: 239, B: 189, A: 255},
		{R: 0, G: 0, B: 255, A: 255},
		{R: 128, G: 0, B: 0, A: 255},
		{R: 255, G: 0, B: 0, A: 255},
		{R: 150, G: 110, B: 0, A: 255},
		{R: 113, G: 82, B: 0, A: 255},
		{R: 83, G: 61, B: 0, A: 255},
		{R: 0, G: 106, B: 0, A: 255},
		{R: 0, G: 66, B: 0, A: 255},
		{R: 0, G: 255, B: 255, A: 255},
		{R: 0, G: 179, B: 179, A: 255},
	}
	return cols[i%len(cols)]
}

func (a *App) drawGmapGen(c *ui.Context, r image.Rectangle) {
	a.drawGmapDialog(c, r)
}

func (a *App) drawSetshapeOld(c *ui.Context, r image.Rectangle) {
	s := &a.tool.setshape
	if s.W == 0 {
		return
	}
	_ = s
}

func (a *App) drawBeautify(c *ui.Context, r image.Rectangle) {
	b := &a.tool.beautify
	if !b.init || b.Input == nil {
		b.init = true
		b.Input = newScriptEditor("1")
		b.Output = newScriptEditor("")
		b.Output.WithOptions(gvcode.ReadOnlyMode(true))
		b.StripComments = true
		b.EnableBeautify = true
	}
	ui.Fill(c.Ops(), r, c.Th.WindowBg)
	footerH := 40
	footer := image.Rect(r.Min.X, r.Max.Y-footerH, r.Max.X, r.Max.Y)
	body := image.Rect(r.Min.X, r.Min.Y, r.Max.X, footer.Min.Y)
	mid := body.Min.X + body.Dx()/2
	in := image.Rect(body.Min.X+8, body.Min.Y+16, mid-4, footer.Min.Y-16)
	out := image.Rect(mid+8, body.Min.Y+16, body.Max.X-8, footer.Min.Y-16)
	pane := func(rect image.Rectangle, title string, copyBtn bool) image.Rectangle {
		ui.Fill(c.Ops(), rect, c.Th.InputBg)
		ui.Stroke(c.Ops(), rect, 1, c.Th.Border)
		hdr := image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+25)
		ui.Fill(c.Ops(), hdr, c.Th.Panel)
		ui.Fill(c.Ops(), image.Rect(hdr.Min.X, hdr.Max.Y-1, hdr.Max.X, hdr.Max.Y), c.Th.Border)
		c.TextMid(image.Rect(hdr.Min.X+8, hdr.Min.Y, hdr.Max.X-70, hdr.Max.Y), title, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		if copyBtn {
			if c.Button(a.bs("bfCopyOutput"), image.Rect(hdr.Max.X-62, hdr.Min.Y+2, hdr.Max.X-4, hdr.Max.Y-2), "Copy", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 4}) {
				text := b.Output.Text()
				if text != "" {
					c.Gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
					a.status = "Beautified script copied"
				}
			}
		}
		return image.Rect(rect.Min.X+1, hdr.Max.Y, rect.Max.X-1, rect.Max.Y-1)
	}
	inBody := pane(in, "Input", false)
	outBody := pane(out, "Output", true)
	a.layoutScriptEditor(c, inBody, &b.assist, b.Input)
	func() {
		defer op.Offset(outBody.Min).Push(c.Ops()).Pop()
		defer clip.Rect(image.Rectangle{Max: outBody.Size()}).Push(c.Ops()).Pop()
		sub := c.Gtx
		sub.Constraints = layout.Exact(outBody.Size())
		b.Output.Layout(sub, c.Fonts.Shaper)
	}()

	ui.Fill(c.Ops(), footer, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(footer.Min.X, footer.Min.Y, footer.Max.X, footer.Min.Y+1), c.Th.Border)
	fy := footer.Min.Y + 7
	langs := []string{"Graal Script", "JavaScript"}
	sel := b.Language % len(langs)
	lr := image.Rect(footer.Min.X+8, fy, footer.Min.X+110, fy+26)
	a.dropdownButton(c, "bfLang", lr, langs[sel], langs, sel, func(i int) { b.Language = i })
	cx := footer.Min.X + 122
	b.StripComments = c.Checkbox(a.bs("bfStripComments"), image.Rect(cx, fy, cx+130, fy+26), "Strip Comments", b.StripComments)
	cx += 130
	b.StripSpaces = c.Checkbox(a.bs("bfStripSpaces"), image.Rect(cx, fy, cx+126, fy+26), "Strip Spaces", b.StripSpaces)
	cx += 126
	b.EnableBeautify = c.Checkbox(a.bs("bfEnable"), image.Rect(cx, fy, cx+132, fy+26), "Beautify Code", b.EnableBeautify)
	cx += 138
	indents := []string{"2 Spaces", "4 Spaces", "Tab"}
	is := b.IndentMode % len(indents)
	ir := image.Rect(cx, fy, cx+92, fy+26)
	a.dropdownButton(c, "bfIndent", ir, indents[is], indents, is, func(i int) { b.IndentMode = i })
	if c.Button(a.bs("bfRun"), image.Rect(cx+100, fy, cx+166, fy+26), "Process", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 8}) {
		code := b.Input.Text()
		if b.StripComments {
			code = script.StripComments(code)
		}
		if b.StripSpaces {
			code = script.StripBlankLines(code)
		}
		if b.EnableBeautify {
			code = script.Beautify(code, []string{"2", "4", "tab"}[is])
		}
		b.Output.SetText(code)
		b.Output.SetSyntaxTokens(script.Highlight(code)...)
	}
	if c.Button(a.bs("bfClear"), image.Rect(cx+174, fy, cx+238, fy+26), "Clear", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 8}) {
		b.Input.SetText("")
		b.Output.SetText("")
		b.Output.SetSyntaxTokens(nil...)
	}
}

// drawParticle is implemented in particleui.go.
func (a *App) drawParticlePlaceholder(c *ui.Context, r image.Rectangle) {
	a.drawParticle(c, r)
}
