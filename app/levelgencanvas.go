package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

const lgHistoryMax = 100

var lgZoomFactors = []float64{0.25, 0.5, 0.75, 1, 1.5, 2, 3, 4, 6, 8}

type lgSnapshot struct {
	W, H int
	Grid []lgRGB
}

type lgSession struct {
	Version         int      `json:"version"`
	UpdatedAt       int64    `json:"updatedAt"`
	Width           int      `json:"width"`
	Height          int      `json:"height"`
	Pixels          []string `json:"pixels"`
	ZoomLevel       *int     `json:"zoomLevel"`
	PanX            *float64 `json:"panX"`
	PanY            *float64 `json:"panY"`
	ShowGrid        *bool    `json:"showGrid"`
	SelectedPalette int      `json:"selectedPalette"`
	Tool            string   `json:"tool"`
}

func lgPaletteRGB(i int) lgRGB {
	c := paletteColor(i)
	return lgRGB{R: int(c.R), G: int(c.G), B: int(c.B)}
}

func lgFilled(n int, c lgRGB) []lgRGB {
	out := make([]lgRGB, n)
	for i := range out {
		out[i] = c
	}
	return out
}

func lgRound(v float64) int { return int(math.Floor(v + 0.5)) }

func lgSize(text string) int {
	text = strings.TrimSpace(text)
	end := 0
	for end < len(text) && (text[end] >= '0' && text[end] <= '9' || end == 0 && (text[end] == '-' || text[end] == '+')) {
		end++
	}
	n, err := strconv.Atoi(text[:end])
	if err != nil || n == 0 {
		n = 32
	}
	return clamp(n, 8, 128)
}

func (g *levelGenTool) cellSize() float64 {
	return math.Max(2, float64(400/max(g.W, g.H))*g.Zoom)
}

func (g *levelGenTool) changed() { g.dirty, g.stale, g.Preview.stale = true, true, true }

func (g *levelGenTool) stepZoom(dir int, anchorX, anchorY float64) {
	old := g.Zoom
	g.ZoomLevel = clamp(g.ZoomLevel+dir, 0, len(lgZoomFactors)-1)
	g.Zoom = lgZoomFactors[g.ZoomLevel]
	if old == g.Zoom {
		return
	}
	ratio := g.Zoom / old
	g.PanX, g.PanY = anchorX-(anchorX-g.PanX)*ratio, anchorY-(anchorY-g.PanY)*ratio
	g.dirty = true
}

func (g *levelGenTool) tileAt(p image.Point) (int, int, bool) {
	cell := g.cellSize()
	x, y := int(math.Floor(float64(p.X-lgRound(g.PanX))/cell)), int(math.Floor(float64(p.Y-lgRound(g.PanY))/cell))
	return x, y, x >= 0 && y >= 0 && x < g.W && y < g.H
}

func (g *levelGenTool) paintAt(p image.Point) {
	if x, y, ok := g.tileAt(p); ok {
		g.Grid[y*g.W+x] = lgPaletteRGB(g.Brush)
		g.changed()
	}
}

func (g *levelGenTool) fillAt(p image.Point) {
	x, y, ok := g.tileAt(p)
	if !ok {
		return
	}
	replacement, target := lgPaletteRGB(g.Brush), g.Grid[y*g.W+x]
	if target == replacement {
		return
	}
	stack := []int{y*g.W + x}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if g.Grid[i] != target {
			continue
		}
		g.Grid[i] = replacement
		px, py := i%g.W, i/g.W
		if px > 0 {
			stack = append(stack, i-1)
		}
		if px+1 < g.W {
			stack = append(stack, i+1)
		}
		if py > 0 {
			stack = append(stack, i-g.W)
		}
		if py+1 < g.H {
			stack = append(stack, i+g.W)
		}
	}
	g.changed()
}

func (g *levelGenTool) snapshot() lgSnapshot {
	return lgSnapshot{W: g.W, H: g.H, Grid: append([]lgRGB(nil), g.Grid...)}
}

func (g *levelGenTool) remember() {
	g.undo = append(g.undo, g.snapshot())
	if len(g.undo) > lgHistoryMax {
		g.undo = g.undo[1:]
	}
	g.redo = nil
}

func (a *App) syncLevelGenSize(g *levelGenTool) {
	a.input("lgW").SetText(strconv.Itoa(g.W))
	a.input("lgH").SetText(strconv.Itoa(g.H))
}

func (a *App) stepLevelGenHistory(from, to *[]lgSnapshot) {
	g := &a.tool.levelGen
	if len(*from) == 0 {
		return
	}
	s := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, g.snapshot())
	g.W, g.H, g.Grid = s.W, s.H, s.Grid
	a.syncLevelGenSize(g)
	g.changed()
}

func (a *App) undoLevelGen() { a.stepLevelGenHistory(&a.tool.levelGen.undo, &a.tool.levelGen.redo) }

func (a *App) redoLevelGen() { a.stepLevelGenHistory(&a.tool.levelGen.redo, &a.tool.levelGen.undo) }

func (a *App) newLevelGenGrid(g *levelGenTool) {
	g.remember()
	g.W, g.H = lgSize(a.input("lgW").Editor.Text()), lgSize(a.input("lgH").Editor.Text())
	g.Grid = lgFilled(g.W*g.H, lgPaletteRGB(0))
	a.syncLevelGenSize(g)
	g.changed()
}

func (a *App) applyLevelGenImage(data []byte) bool {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 8 || cfg.Height < 8 || cfg.Width > 128 || cfg.Height > 128 {
		return false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return false
	}
	screen := image.NewNRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	draw.Draw(screen, img.Bounds(), img, img.Bounds().Min, draw.Src)
	g := &a.tool.levelGen
	g.remember()
	g.W, g.H, g.Grid = cfg.Width, cfg.Height, make([]lgRGB, cfg.Width*cfg.Height)
	for i := range g.Grid {
		if c := screen.NRGBAAt(i%g.W, i/g.W); c.A != 0 {
			g.Grid[i] = lgRGB{R: int(c.R), G: int(c.G), B: int(c.B)}
		}
	}
	a.syncLevelGenSize(g)
	g.changed()
	return true
}

func (a *App) loadLevelGenExample() {
	if data, err := assets.Read("images/levelgen.png"); err == nil {
		a.applyLevelGenImage(data)
	}
}

func (a *App) loadLevelGenFile(name string, data []byte) {
	if ext := strings.ToLower(filepath.Ext(name)); ext != ".png" && ext != ".gif" {
		return
	}
	a.queueUI(func() { a.applyLevelGenImage(data) })
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *App) chooseLevelGenImage() {
	if runtime.GOOS == "js" {
		pickJSONFile(".png,.gif", a.loadLevelGenFile)
		return
	}
	ex := a.explorer
	if ex == nil {
		return
	}
	go func() {
		rc, err := chooseFile(ex, ".png", ".gif")
		if err != nil || rc == nil {
			return
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return
		}
		name := "map.png"
		switch f := rc.(type) {
		case *os.File:
			name = f.Name()
		case interface{ URI() string }:
			if u := f.URI(); u != "" {
				name = u
			}
		}
		a.loadLevelGenFile(name, data)
	}()
}

func (g *levelGenTool) image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, g.W, g.H))
	for i, c := range g.Grid {
		img.SetRGBA(i%g.W, i/g.W, color.RGBA{R: uint8(c.R), G: uint8(c.G), B: uint8(c.B), A: 255})
	}
	return img
}

func (g *levelGenTool) pngBytes() ([]byte, error) {
	var b bytes.Buffer
	err := png.Encode(&b, g.image())
	return b.Bytes(), err
}

func (a *App) saveLevelGenImage(g *levelGenTool) {
	data, err := g.pngBytes()
	if err != nil {
		a.status = "Could not save the map image: " + err.Error()
		return
	}
	if runtime.GOOS == "js" {
		downloadFile("map.png", data)
		return
	}
	a.saveBytesNative("map.png", data)
}

func (g *levelGenTool) session() lgSession {
	tool := "draw"
	if g.FillTool {
		tool = "fill"
	}
	pixels := make([]string, len(g.Grid))
	for i, c := range g.Grid {
		pixels[i] = fmt.Sprintf("rgb(%d,%d,%d)", c.R, c.G, c.B)
	}
	return lgSession{Version: 2, UpdatedAt: time.Now().UnixMilli(), Width: g.W, Height: g.H, Pixels: pixels, ZoomLevel: &g.ZoomLevel, PanX: &g.PanX, PanY: &g.PanY, ShowGrid: &g.ShowGrid, SelectedPalette: g.Brush, Tool: tool}
}

func (g *levelGenTool) applySession(data []byte) bool {
	var s lgSession
	if json.Unmarshal(data, &s) != nil || s.Width < 8 || s.Width > 128 || s.Height < 8 || s.Height > 128 || len(s.Pixels) != s.Width*s.Height {
		return false
	}
	grid := make([]lgRGB, len(s.Pixels))
	for i, p := range s.Pixels {
		c := &grid[i]
		if n, err := fmt.Sscanf(p, "rgb(%d,%d,%d)", &c.R, &c.G, &c.B); n != 3 || err != nil {
			return false
		}
	}
	g.W, g.H, g.Grid, g.ZoomLevel, g.PanX, g.PanY = s.Width, s.Height, grid, 3, 20, 20
	if s.ZoomLevel != nil {
		g.ZoomLevel = clamp(*s.ZoomLevel, 0, len(lgZoomFactors)-1)
	}
	if s.PanX != nil {
		g.PanX = *s.PanX
	}
	if s.PanY != nil {
		g.PanY = *s.PanY
	}
	g.Zoom, g.ShowGrid = lgZoomFactors[g.ZoomLevel], s.ShowGrid == nil || *s.ShowGrid
	g.Brush, g.FillTool, g.stale, g.Preview.stale = clamp(s.SelectedPalette, 0, 11), s.Tool == "fill", true, true
	return true
}

func (a *App) saveLevelGenSession() {
	a.tool.levelGen.dirty = false
	if data, err := json.Marshal(a.tool.levelGen.session()); err == nil {
		a.writeLevelGenStore(data)
	}
}

func (a *App) levelGenInput(c *ui.Context, canvas image.Rectangle) {
	g := &a.tool.levelGen
	cursor := pointer.CursorCrosshair
	if g.FillTool {
		cursor = pointer.CursorNone
	}
	info, register := g.Area.Update(c.Gtx, canvas, cursor)
	register()
	g.hover, g.hoverAt = info.Hover && !g.ShowInfo && !g.ShowGenerate, info.Position
	if g.ShowInfo || g.ShowGenerate {
		g.painting, g.panning = false, false
		return
	}
	for steps := info.ScrollSteps; steps != 0; steps += sign(steps) {
		g.stepZoom(sign(steps), float64(info.ScrollAt.X), float64(info.ScrollAt.Y))
	}
	if info.PanStarted {
		g.panning, g.panStart, g.panStartX, g.panStartY = true, info.Origin, g.PanX, g.PanY
	}
	if g.panning && (info.Panning || info.PanReleased) {
		g.PanX, g.PanY = g.panStartX+float64(info.Position.X-g.panStart.X), g.panStartY+float64(info.Position.Y-g.panStart.Y)
		g.dirty = true
	}
	if info.PanReleased {
		g.panning = false
	}
	if info.Started {
		c.Gtx.Execute(key.FocusCmd{Tag: a})
		g.remember()
		if g.FillTool {
			g.fillAt(info.Origin)
		} else {
			g.painting = true
			g.paintAt(info.Origin)
		}
	}
	if g.painting && (info.Dragging || info.Released) {
		g.paintAt(info.Position)
	}
	if !info.Pressed {
		g.painting = false
	}
}

func (g *levelGenTool) draw(ops *op.Ops, canvas image.Rectangle) {
	defer clip.Rect(canvas).Push(ops).Pop()
	defer func() {
		if !g.FillTool || !g.hover {
			return
		}
		p := canvas.Min.Add(g.hoverAt)
		black, white := color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		ui.Fill(ops, image.Rect(-3, -8, 4, 9).Add(p), black)
		ui.Fill(ops, image.Rect(-8, -3, 9, 4).Add(p), black)
		ui.Fill(ops, image.Rect(-2, -7, 3, 8).Add(p), white)
		ui.Fill(ops, image.Rect(-7, -2, 8, 3).Add(p), white)
	}()
	cell := g.cellSize()
	origin := canvas.Min.Add(image.Pt(lgRound(g.PanX), lgRound(g.PanY)))
	gw, gh := float64(g.W)*cell, float64(g.H)*cell
	ui.MarkRect("levelgen.grid", image.Rectangle{Min: origin, Max: origin.Add(image.Pt(lgRound(gw), lgRound(gh)))})
	if g.stale || g.bitmap.Size() != image.Pt(g.W, g.H) {
		g.bitmap, g.stale = paint.NewImageOp(g.image()), false
		g.bitmap.Filter = paint.FilterNearest
	}
	func() {
		defer op.Offset(origin).Push(ops).Pop()
		defer op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(cell), float32(cell)))).Push(ops).Pop()
		defer clip.Rect(image.Rect(0, 0, g.W, g.H)).Push(ops).Pop()
		g.bitmap.Add(ops)
		paint.PaintOp{}.Add(ops)
	}()
	if !g.ShowGrid || cell < 4 {
		return
	}
	var p clip.Path
	p.Begin(ops)
	line := func(x0, y0, x1, y1 float64) {
		p.MoveTo(f32.Pt(float32(x0), float32(y0)))
		p.LineTo(f32.Pt(float32(x1), float32(y0)))
		p.LineTo(f32.Pt(float32(x1), float32(y1)))
		p.LineTo(f32.Pt(float32(x0), float32(y1)))
		p.Close()
	}
	ox, oy := float64(origin.X), float64(origin.Y)
	for x := 0; x <= g.W; x++ {
		px := ox + float64(x)*cell
		line(px, oy, px+1, oy+gh)
	}
	for y := 0; y <= g.H; y++ {
		py := oy + float64(y)*cell
		line(ox, py, ox+gw, py+1)
	}
	paint.FillShape(ops, color.NRGBA{R: 0x77, G: 0x77, B: 0x77, A: 255}, clip.Outline{Path: p.End()}.Op())
}
