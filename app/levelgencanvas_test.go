package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func lgHarness(t *testing.T) (*App, *levelGenTool, *smokeHarness, image.Rectangle) {
	t.Helper()
	a := New(nil)
	a.openUtility(KindLevelGen, "Level Generator")
	h := newSmokeHarness(t, a)
	h.frame()
	r := ui.DebugRects()["levelgen.canvas"]
	return a, &a.tool.levelGen, h, image.Rect(r[0], r[1], r[2], r[3])
}

func (h *smokeHarness) mouse(kind pointer.Kind, p image.Point, buttons pointer.Buttons) {
	h.r.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y)), Buttons: buttons})
	h.frame()
}

func TestLevelGenCellSize(t *testing.T) {
	for _, c := range []struct {
		size       int
		zoom, want float64
	}{{32, 0.25, 3}, {32, 0.75, 9}, {32, 1, 12}, {32, 8, 96}, {128, 0.25, 2}, {128, 1, 3}, {128, 1.5, 4.5}, {128, 8, 24}} {
		g := &levelGenTool{W: c.size, H: c.size, Zoom: c.zoom}
		if got := g.cellSize(); got != c.want {
			t.Fatalf("%d @ %v = %v want %v", c.size, c.zoom, got, c.want)
		}
	}
}

func TestLevelGenZoomAnchorAndClamp(t *testing.T) {
	g := newLevelGen()
	anchor := image.Pt(200, 150)
	x, y, _ := g.tileAt(anchor)
	g.stepZoom(1, 200, 150)
	if nx, ny, _ := g.tileAt(anchor); nx != x || ny != y || g.Zoom != 1.5 {
		t.Fatalf("anchor %d,%d -> %d,%d zoom %v", x, y, nx, ny, g.Zoom)
	}
	for range 20 {
		g.stepZoom(1, 200, 150)
	}
	px := g.PanX
	g.stepZoom(1, 0, 0)
	if g.ZoomLevel != 9 || g.Zoom != 8 || g.PanX != px {
		t.Fatalf("upper clamp %d %v", g.ZoomLevel, g.Zoom)
	}
	for range 20 {
		g.stepZoom(-1, 200, 150)
	}
	if g.ZoomLevel != 0 || g.Zoom != 0.25 {
		t.Fatalf("lower clamp %d %v", g.ZoomLevel, g.Zoom)
	}
}

func TestLevelGenPointer(t *testing.T) {
	a, g, h, cv := lgHarness(t)
	start := cv.Min.Add(image.Pt(100, 100))
	h.mouse(pointer.Move, start, 0)
	h.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(float32(start.X), float32(start.Y)), Scroll: f32.Pt(0, -120)})
	h.frame()
	if g.ZoomLevel != 4 || g.PanX != -20 || g.PanY != -20 {
		t.Fatalf("wheel level %d pan %v,%v", g.ZoomLevel, g.PanX, g.PanY)
	}
	h.mouse(pointer.Press, start, pointer.ButtonSecondary)
	h.mouse(pointer.Move, start.Add(image.Pt(30, 10)), pointer.ButtonSecondary)
	h.mouse(pointer.Move, start.Add(image.Pt(60, 40)), pointer.ButtonSecondary)
	h.mouse(pointer.Release, start.Add(image.Pt(60, 40)), 0)
	if g.PanX != 40 || g.PanY != 20 || len(g.undo) != 0 {
		t.Fatalf("pan %v,%v undo %d", g.PanX, g.PanY, len(g.undo))
	}
	g.Brush = 2
	p := cv.Min.Add(image.Pt(40+18*3+5, 20+18*2+5))
	h.mouse(pointer.Move, p, 0)
	h.mouse(pointer.Press, p, pointer.ButtonPrimary)
	h.mouse(pointer.Move, p.Add(image.Pt(18, 0)), pointer.ButtonPrimary)
	h.mouse(pointer.Release, p.Add(image.Pt(18, 0)), 0)
	water, grass := lgPaletteRGB(2), lgPaletteRGB(0)
	if g.Grid[2*32+3] != water || g.Grid[2*32+4] != water || g.Grid[2*32+5] != grass || len(g.undo) != 1 {
		t.Fatalf("paint %v undo %d", g.Grid[2*32+3:2*32+6], len(g.undo))
	}
	a.handleKey(key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Press})
	if g.Grid[2*32+3] != grass {
		t.Fatal("undo")
	}
	a.handleKey(key.Event{Name: "Y", Modifiers: key.ModShortcut, State: key.Press})
	if g.Grid[2*32+3] != water {
		t.Fatal("redo")
	}
	g.FillTool, g.Brush = true, 5
	h.frame()
	h.mouse(pointer.Press, p, pointer.ButtonPrimary)
	h.mouse(pointer.Release, p, 0)
	if g.Grid[2*32+3] != lgPaletteRGB(5) || g.Grid[2*32+4] != lgPaletteRGB(5) || g.Grid[0] != grass {
		t.Fatal("fill")
	}
}

func TestLevelGenNewGridAndHistory(t *testing.T) {
	a, g, h, _ := lgHarness(t)
	up := ui.DebugRects()["levelgen:lgWUp"]
	h.click(up[0]+3, up[1]+3)
	if g.W != 32 || a.input("lgW").Editor.Text() != "33" {
		t.Fatalf("spinner resized %d text %q", g.W, a.input("lgW").Editor.Text())
	}
	a.input("lgH").SetText("500")
	a.newLevelGenGrid(g)
	if g.W != 33 || g.H != 128 || len(g.Grid) != 33*128 || a.input("lgH").Editor.Text() != "128" {
		t.Fatalf("new grid %dx%d", g.W, g.H)
	}
	a.undoLevelGen()
	if g.W != 32 || g.H != 32 || a.input("lgW").Editor.Text() != "32" {
		t.Fatalf("undo size %dx%d", g.W, g.H)
	}
	for range 150 {
		g.remember()
	}
	if len(g.undo) != lgHistoryMax || len(g.redo) != 0 {
		t.Fatalf("history %d/%d", len(g.undo), len(g.redo))
	}
	for text, want := range map[string]int{"": 32, "0": 32, "abc": 32, "12.7": 12, "-4": 8, "999": 128} {
		if got := lgSize(text); got != want {
			t.Fatalf("size %q = %d want %d", text, got, want)
		}
	}
}

func TestLevelGenExampleAndSave(t *testing.T) {
	a, g, _, _ := lgHarness(t)
	a.loadLevelGenExample()
	a.tool.levelGen.stepZoom(1, 20, 20)
	renderToSize(t, a, "levelgen-example", 960, 700)
	if g.W != 128 || g.H != 128 {
		t.Fatalf("example %dx%d", g.W, g.H)
	}
	data, err := assets.Read("images/levelgen.png")
	if err != nil {
		t.Fatal(err)
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	palette := make([]lgRGB, 12)
	for i := range palette {
		palette[i] = lgPaletteRGB(i)
	}
	for i, c := range g.Grid {
		if w := color.NRGBAModel.Convert(src.At(i%128, i/128)).(color.NRGBA); c != (lgRGB{int(w.R), int(w.G), int(w.B)}) {
			t.Fatalf("pixel %d %v want %v", i, c, w)
		}
		if !slices.Contains(palette, c) {
			t.Fatalf("pixel %d not in palette %v", i, c)
		}
	}
	g.Grid[0] = lgRGB{1, 2, 3}
	saved, err := g.pngBytes()
	if err != nil {
		t.Fatal(err)
	}
	want := append([]lgRGB(nil), g.Grid...)
	if !a.applyLevelGenImage(saved) || g.W != 128 || !slices.Equal(g.Grid, want) {
		t.Fatal("save/load round trip")
	}
	var small bytes.Buffer
	if err := png.Encode(&small, image.NewRGBA(image.Rect(0, 0, 7, 40))); err != nil {
		t.Fatal(err)
	}
	if a.applyLevelGenImage(small.Bytes()) || g.W != 128 {
		t.Fatal("undersized image accepted")
	}
}

func TestLevelGenSession(t *testing.T) {
	if err := os.MkdirAll("../build", 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("../build", "lgsession")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	open := func() (*App, *levelGenTool, *smokeHarness) {
		a := New(nil)
		a.settingsPath = filepath.Join(dir, "settings.json")
		a.openUtility(KindLevelGen, "Level Generator")
		return a, &a.tool.levelGen, newSmokeHarness(t, a)
	}
	_, g, h := open()
	g.Grid[5], g.Brush, g.FillTool, g.ShowGrid, g.dirty = lgRGB{9, 8, 7}, 4, true, false, true
	g.stepZoom(1, 10, 10)
	h.frame()
	_, r, _ := open()
	if r.Grid[5] != (lgRGB{9, 8, 7}) || r.Brush != 4 || !r.FillTool || r.ShowGrid || r.ZoomLevel != 4 || r.Zoom != 1.5 || r.PanX != g.PanX {
		t.Fatalf("restored zoom %d brush %d", r.ZoomLevel, r.Brush)
	}
}
