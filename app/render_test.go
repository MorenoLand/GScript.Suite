package app

import (
	"image"
	"image/png"
	"os"
	"strconv"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

func TestRenderShell(t *testing.T) {
	a := New(nil)
	renderTo(t, a, "render-shell")
}

func renderTo(t *testing.T, a *App, name string) *image.RGBA {
	t.Helper()
	w, err := headless.NewWindow(1200, 800)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	var img *image.RGBA
	for frame := 0; frame < 3; frame++ {
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(1200, 800)),
			Now:         time.Now().Add(time.Duration(frame) * 50 * time.Millisecond),
		}
		a.Layout(gtx)
		if err := w.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		img = image.NewRGBA(image.Rect(0, 0, 1200, 800))
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.MkdirAll("../build", 0o755)
	f, err := os.Create("../build/" + name + ".png")
	if err == nil {
		_ = png.Encode(f, img)
		f.Close()
	}
	// The title bar must be the Suite colour, not the default white.
	r, g, b, _ := img.At(10, 10).RGBA()
	if r>>8 > 60 || g>>8 > 60 || b>>8 > 60 {
		t.Fatalf("title bar not dark: %d %d %d", r>>8, g>>8, b>>8)
	}
	return img
}

func TestRenderGani(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	renderTo(t, a, "render-gani")
}

func TestRenderMovieMode(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	an.Movie = true
	an.FrameCount = 100
	gv.movieSel = 0
	a.movieAddItem(an, gv, "CHAR")
	gv.frame = 0
	a.movieAddKey(an, gv)
	gv.frame = 5
	a.movieAddKey(an, gv)
	gv.frame = 0
	renderTo(t, a, "render-movie")
}

func TestRenderMovieTextFields(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	an.Movie = true
	an.FrameCount = 100
	a.movieAddItem(an, gv, "TEXT")
	renderTo(t, a, "render-movie-text")
}

func TestRenderMovieTextCanvas(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	an.Movie = true
	an.FrameCount = 100
	a.movieAddItem(an, gv, "TEXT")
	it := a.movieSelectedItem(an, gv)
	it.Frames[gv.frame] = `name=Text0,dir=2,layer=1,visible=true,dx=0,dy=-32,text=The quick brown fox jumps over the lazy dog and keeps on running past the fence,font=Tempus Sans ITC,color=FFD700,zoom=1,wordwrap=true,shaded=true,centered=true,underline=true,strikeout=true`
	renderTo(t, a, "render-movie-text-canvas")
}

func TestRenderMovieSoundFields(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	an.Movie = true
	an.FrameCount = 100
	a.movieAddItem(an, gv, "SOUND")
	renderTo(t, a, "render-movie-sound")
}

func TestRenderGaniSelection(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	if len(an.Frames) == 0 || len(an.Frames[0].Dirs[2]) == 0 {
		t.Fatal("missing walk frame")
	}
	gv.frame = 0
	gv.dir = 2
	gv.pieceSel = 0
	gv.pieceSelSet = map[int]bool{0: true}
	gv.selFrame, gv.selDir = 0, 2
	gv.selected = an.Frames[0].Dirs[2][0].SpriteIndex
	renderTo(t, a, "render-gani-selection")
}

func TestRenderGaniRotated(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	gv.frame = 0
	gv.dir = 2
	gv.pieceSel = 3
	gv.pieceSelSet = map[int]bool{3: true}
	gv.selFrame, gv.selDir = 0, 2
	sp := an.ResolvePiece(an.Frames[0].Dirs[2][3])
	sp.Rotation = 30
	sp.XScale = 1.4
	sp.YScale = 1.2
	gv.selected = sp.Index
	renderTo(t, a, "render-gani-rotated")
	if sp.Rotation != 30 || sp.XScale != 1.4 || sp.YScale != 1.2 {
		t.Fatalf("transform reset by panel: rot=%g sx=%g sy=%g", sp.Rotation, sp.XScale, sp.YScale)
	}
}

func TestRenderSpritePreview(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, gv, _ := a.activeGani()
	gv.selected = 102
	sp := an.Sprites[102]
	sp.Attached = []gani.Attach{{Index: 12, Offset: image.Pt(40, 0)}}
	sp.Rotation = 25
	sp.XScale = 1.2
	gv.spriteEditScroll.Offset = 420
	renderTo(t, a, "render-sprite-preview")
}

func TestRenderParticle(t *testing.T) {
	a := New(nil)
	a.openUtility(KindParticle, "Particle Emulator")
	// Prime the emitter so the screenshot contains live particles.
	for i := 0; i < 30; i++ {
		if a.tool.particle.system != nil {
			a.tool.particle.system.Update(0.05)
		} else {
			break
		}
	}
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1200, 800)), Now: time.Now()}
	a.Layout(gtx)
	for i := 0; i < 20; i++ {
		a.tool.particle.system.Update(0.02)
	}
	renderTo(t, a, "render-particle")
}

func TestRenderScript(t *testing.T) {
	a := New(nil)
	ed, err := level.OpenBundled("house1.graal")
	if err != nil {
		t.Fatal(err)
	}
	a.docs[0].Level = ed
	a.docs[0].Title = ed.Title()
	a.openScript(a.docs[0], 1)
	a.active = len(a.docs) - 1
	renderTo(t, a, "render-script")
}

func TestRenderUtils(t *testing.T) {
	for _, k := range []Kind{KindLevelGen, KindGmapGen, KindSetshape, KindBeautify} {
		a := New(nil)
		a.openUtility(k, "tool")
		img := renderTo(t, a, "render-util-"+strconv.Itoa(int(k)))
		_ = img
	}
}

func TestRenderDialogs(t *testing.T) {
	a := New(nil)
	a.showAbout = true
	renderTo(t, a, "render-about")
	a.showAbout = false
	a.showSettings = true
	renderTo(t, a, "render-settings")
	a.showSettings = false
	a.showOpen = true
	renderTo(t, a, "render-open")
	a.showOpen = false
	a.showSaveAs = true
	renderTo(t, a, "render-saveas")
}

func TestRenderPlay(t *testing.T) {
	a := New(nil)
	a.togglePlay()
	renderTo(t, a, "render-play")
}

func TestRenderObjectDialog(t *testing.T) {
	a := New(nil)
	ed, err := level.OpenBundled("house1.graal")
	if err != nil {
		t.Fatal(err)
	}
	a.docs[0].Level = ed
	a.openObjectEditor(ed, 31, 26)
	renderTo(t, a, "render-object")
}

func TestRenderGmapDialog(t *testing.T) {
	a := New(nil)
	a.showGmap = true
	renderTo(t, a, "render-gmap-dialog")
}

func TestRenderGMap(t *testing.T) {
	a := New(nil)
	gm := &levelfmt.GMap{Width: 2, Height: 2, MapSeed: 7, BaseHeight: 8, MapHeight: 32, MapChaos: 0.6, EvenBorders: true, Generated: "world_a.nw", Raw: []byte("GRMAP001\nWIDTH 2\nHEIGHT 2\nGENERATED world_a.nw\n")}
	gm.Regenerate(false)
	ed, err := level.LoadData(gm.SaveText(), "world.gmap")
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			ed.Level.SetTile(0, x, y, 0)
		}
	}
	ed.CenterView(900, 620)
	a.docs[0].Level = ed
	a.docs[0].Title = ed.Title()
	renderTo(t, a, "render-gmap")
}
