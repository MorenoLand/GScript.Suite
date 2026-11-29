package app

import (
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func renderToSize(t *testing.T, a *App, name string, w, h int) {
	t.Helper()
	win, err := headless.NewWindow(w, h)
	if err != nil {
		t.Fatal(err)
	}
	defer win.Release()
	for frame := 0; frame < 3; frame++ {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(w, h)), Now: time.Now().Add(time.Duration(frame) * 50 * time.Millisecond)}
		a.Layout(gtx)
		if err := win.Frame(&ops); err != nil {
			t.Fatal(err)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if err := win.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll("../build", 0o755)
	if f, err := os.Create("../build/" + name + ".png"); err == nil {
		_ = png.Encode(f, img)
		f.Close()
	}
}

func TestGaniLayoutMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	renderToSize(t, a, "gani-layout-1000x700", 1000, 732)
	get := func(name string) image.Rectangle {
		v, ok := ui.DebugRects()[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1]-32, v[2], v[3]-32)
	}
	if r := get("tabs"); r != image.Rect(0, 52, 1000, 84) {
		t.Fatalf("tabs %v", r)
	}
	if r := get("gani.main"); r != image.Rect(0, 84, 1000, 478) {
		t.Fatalf("main %v", r)
	}
	if r := get("gani.left"); r != image.Rect(0, 84, 270, 478) {
		t.Fatalf("left %v", r)
	}
	if r := get("gani.center"); r != image.Rect(274, 84, 746, 478) {
		t.Fatalf("center %v", r)
	}
	if r := get("gani.right"); r != image.Rect(750, 84, 1000, 478) {
		t.Fatalf("right %v", r)
	}
	if r := get("gani.timeline"); r != image.Rect(0, 482, 1000, 700) {
		t.Fatalf("timeline %v", r)
	}
	if r := get("gani.canvas"); r != image.Rect(274, 85, 746, 479) {
		t.Fatalf("canvas %v", r)
	}
	if r := get("gani.sprite:0"); r != image.Rect(4, 137, 85, 242) {
		t.Fatalf("sprite0 %v", r)
	}
	if r := get("gani.sprite:10"); r != image.Rect(89, 137, 170, 242) {
		t.Fatalf("sprite10 %v", r)
	}
	if r := get("gani.sprite:11"); r != image.Rect(174, 137, 255, 242) {
		t.Fatalf("sprite11 %v", r)
	}
	if r := get("gani.sprite:12"); r != image.Rect(4, 246, 85, 351) {
		t.Fatalf("sprite12 %v", r)
	}
	if r := get("gani.timelineHeader"); r != image.Rect(0, 491, 992, 515) {
		t.Fatalf("timeline header %v", r)
	}
	if r := get("gani.timeline.frames"); r != image.Rect(0, 494, 44, 512) {
		t.Fatalf("frames label %v", r)
	}
	if r := get("gani.timeline.count"); r != image.Rect(52, 494, 92, 512) {
		t.Fatalf("frame count %v", r)
	}
	if r := get("gani.timeline.slider"); r != image.Rect(100, 495, 1003, 503) {
		t.Fatalf("slider %v", r)
	}
	if r := get("gani.timeline.duration"); r != image.Rect(1011, 494, 1042, 512) {
		t.Fatalf("duration %v", r)
	}
	if r := get("gani.spriteLabel:id"); r != image.Rect(8, 370, 251, 388) {
		t.Fatalf("id label %v", r)
	}
	if r := get("gani.spriteInput:id"); r != image.Rect(8, 394, 251, 424) {
		t.Fatalf("id input %v", r)
	}
	if r := get("gani.spriteInput:image"); r != image.Rect(8, 534, 251, 564) {
		t.Fatalf("image input %v", r)
	}
	if r := get("gani.spriteInput:comment"); r != image.Rect(8, 610, 251, 640) {
		t.Fatalf("comment input %v", r)
	}
	if r := get("gani.spriteSlider:spSX"); r != image.Rect(8, 690, 251, 706) {
		t.Fatalf("x scale slider %v", r)
	}
	if r := get("gani.spriteInput:spSX"); r != image.Rect(8, 710, 251, 742) {
		t.Fatalf("x scale input %v", r)
	}
	if r := get("gani.spriteSlider:spSY"); r != image.Rect(8, 792, 251, 808) {
		t.Fatalf("y scale slider %v", r)
	}
	if r := get("gani.spriteSlider:spRotate"); r != image.Rect(8, 894, 251, 910) {
		t.Fatalf("rotation slider %v", r)
	}
	if r := get("gani.spriteSlider:spZoom"); r != image.Rect(8, 996, 251, 1012) {
		t.Fatalf("zoom slider %v", r)
	}
	if r := get("dd:spMode"); r != image.Rect(8, 1094, 251, 1124) {
		t.Fatalf("mode dropdown %v", r)
	}
	if r := get("gani.spriteRect:X:"); r != image.Rect(27, 1158, 251, 1188) {
		t.Fatalf("rect X %v", r)
	}
	if r := get("dd:spriteSource"); r != image.Rect(8, 470, 251, 500) {
		t.Fatalf("source combo %v", r)
	}
	if r := get("gani.spriteRect:Y:"); r != image.Rect(27, 1204, 251, 1234) {
		t.Fatalf("rect Y %v", r)
	}
	if r := get("gani.spriteRect:W:"); r != image.Rect(27, 1250, 251, 1280) {
		t.Fatalf("rect W %v", r)
	}
	if r := get("gani.spriteRect:H:"); r != image.Rect(27, 1296, 251, 1326) {
		t.Fatalf("rect H %v", r)
	}
	if r := get("gani.spriteColor"); r != image.Rect(51, 1372, 251, 1404) {
		t.Fatalf("color swatch %v", r)
	}
}

func (h *smokeHarness) dragButton(x0, y0, x1, y1 int, buttons pointer.Buttons) {
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x0), float32(y0))})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Press, Position: f32.Pt(float32(x0), float32(y0)), Buttons: buttons})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32((x0+x1)/2), float32((y0+y1)/2)), Buttons: buttons})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x1), float32(y1)), Buttons: buttons})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(float32(x1), float32(y1)), Buttons: buttons})
	h.frame()
}

func TestSmokeSetshapePan(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.click(936, 16)
	if a.docs[a.active].Kind != KindSetshape {
		t.Fatalf("active kind %v", a.docs[a.active].Kind)
	}
	v, ok := ui.DebugRects()["setshape.grid"]
	if !ok {
		t.Fatal("setshape grid not marked")
	}
	s := &a.tool.setshape
	s.PanX, s.PanY = 0, 0
	cx, cy := (v[0]+v[2])/2, (v[1]+v[3])/2
	h.dragButton(cx, cy, cx-40, cy-30, pointer.ButtonSecondary)
	if s.PanX != -40 || s.PanY != -30 {
		t.Fatalf("pan %d,%d want -40,-30", s.PanX, s.PanY)
	}
}

func TestGaniTimelineHeaderLayout(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	renderTo(t, a, "gani-timeline-header")
	get := func(name string) image.Rectangle {
		v, ok := ui.DebugRects()[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	frames := get("gani.timeline.frames")
	count := get("gani.timeline.count")
	slider := get("gani.timeline.slider")
	duration := get("gani.timeline.duration")
	if frames.Max.X+8 > count.Min.X {
		t.Fatalf("count overlaps label: %v %v", frames, count)
	}
	if count.Max.X+8 > slider.Min.X {
		t.Fatalf("slider overlaps count: %v %v", count, slider)
	}
	if slider.Max.X+8 > duration.Min.X {
		t.Fatalf("duration overlaps slider: %v %v", slider, duration)
	}
}

func TestTabDragPreview(t *testing.T) {
	a := New(nil)
	for _, name := range []string{"ganis/walk.gani", "ganis/carry.gani"} {
		data, err := assets.Read(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.openGani(name, data, ""); err != nil {
			t.Fatal(err)
		}
	}
	a.active = 1
	h := newSmokeHarness(t, a)
	v, ok := ui.DebugRects()["tab:1"]
	if !ok {
		t.Fatal("second tab not marked")
	}
	x, y := (v[0]+v[2])/2, (v[1]+v[3])/2
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x), float32(y))})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Press, Position: f32.Pt(float32(x), float32(y)), Buttons: pointer.ButtonPrimary})
	h.frame()
	first, dragged := ui.DebugRects()["tab:0"], a.docs[1]
	tx, ty := float32(first[0]+8), float32(y+2)
	for i := 0; i < 3; i++ {
		h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(tx+float32(i), ty), Buttons: pointer.ButtonPrimary})
		h.frame()
	}
	if !a.tabBar.DragActive || a.tabBar.DragFrom != 0 || a.docs[0] != dragged || a.docs[a.active] != dragged {
		t.Fatalf("tab not reordered live: active=%v from=%d", a.tabBar.DragActive, a.tabBar.DragFrom)
	}
	if a.tabSnap.doc != dragged || a.tabSnap.size.X != h.gtx.Constraints.Max.X || a.tabBar.DragX != int(tx)+2 || a.tabBar.DragY != int(ty) {
		t.Fatalf("tab preview state: size=%v pointer=%d,%d", a.tabSnap.size, a.tabBar.DragX, a.tabBar.DragY)
	}
	renderTo(t, a, "tab-drag-preview")
	h.r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(tx+2, ty)})
	h.frame()
	if a.tabBar.DragFrom != -1 || a.tabBar.DragActive || a.tabSnap.doc != nil || a.docs[0] != dragged {
		t.Fatalf("tab drag not cleared: %d", a.tabBar.DragFrom)
	}
}

func TestSetshapeCutSelection(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.click(936, 16)
	if a.docs[a.active].Kind != KindSetshape {
		t.Fatalf("active kind %v", a.docs[a.active].Kind)
	}
	s := &a.tool.setshape
	s.CutMode = true
	s.Zoom = 2
	h.frame()
	v, ok := ui.DebugRects()["setshape.canvas"]
	if !ok {
		t.Fatal("setshape canvas not marked")
	}
	canvas := image.Rect(v[0], v[1], v[2], v[3])
	x, y := canvas.Min.X+64, canvas.Min.Y+64
	h.dragButton(x, y, x+64, y+40, pointer.ButtonPrimary)
	if !s.SelActive {
		t.Fatal("cut selection not active")
	}
	if int(s.SelX) != 32 || int(s.SelY) != 32 || int(s.SelW) != 32 || int(s.SelH) != 20 {
		t.Fatalf("selection %g,%g %gx%g", s.SelX, s.SelY, s.SelW, s.SelH)
	}
	want := "setimgpart(imagename.png, 32, 32, 32, 20);"
	if got := setimgpartLine(s); got != want {
		t.Fatalf("line %q want %q", got, want)
	}
	h.dragButton(canvas.Min.X+48, canvas.Min.Y+96, canvas.Min.X+128, canvas.Min.Y+160, pointer.ButtonSecondary)
	if int(s.SelX) != 16 || int(s.SelY) != 48 || int(s.SelW) != 48 || int(s.SelH) != 32 {
		t.Fatalf("right selection %g,%g %gx%g", s.SelX, s.SelY, s.SelW, s.SelH)
	}
	if got := setimgpartLine(s); got != "setimgpart(imagename.png, 16, 48, 48, 32);" {
		t.Fatalf("right line %q", got)
	}
	renderTo(t, a, "setshape-cut-selection")
	appendSetimgpart(s, "hero")
	want = "setimgpart(imagename.png, 16, 48, 48, 32); // hero"
	if s.SetimgText != want || !s.ShowSetimg {
		t.Fatalf("append %q show=%v", s.SetimgText, s.ShowSetimg)
	}
}

func TestRenderSetshapeTiles(t *testing.T) {
	a := New(nil)
	a.openUtility(KindSetshape, "Setshape2")
	s := &a.tool.setshape
	s.W, s.H = 16, 12
	s.Zoom = 2
	s.Tiles = make([]int, s.W*s.H)
	for i := 0; i < 6; i++ {
		s.Tiles[i] = 12
	}
	s.Tiles[s.W+2] = 8
	s.Tiles[2*s.W+4] = 22
	renderTo(t, a, "setshape-tiles")
}

func TestSetshapeImageGrid(t *testing.T) {
	s := &setshapeTool{W: 64, H: 64}
	s.Tiles = make([]int, s.W*s.H)
	s.Tiles[5] = 12
	s.Background = image.NewRGBA(image.Rect(0, 0, 1000, 1200))
	ensureGridFitsImage(s)
	if s.W != 64 || s.H != 75 {
		t.Fatalf("grid %dx%d want 64x75", s.W, s.H)
	}
	if s.Tiles[5] != 12 {
		t.Fatalf("tiles not preserved: %d", s.Tiles[5])
	}
}

func TestLevelDragSelection(t *testing.T) {
	a := New(nil)
	ed := level.New()
	ed.CenterView(900, 620)
	a.addLevelTab(ed)
	h := newSmokeHarness(t, a)
	ed.Tool = level.ToolSelect
	h.frame()
	v, ok := ui.DebugRects()["canvas"]
	if !ok {
		t.Fatal("level canvas not marked")
	}
	canvas := image.Rect(v[0], v[1], v[2], v[3])
	cx, cy := canvas.Min.X+canvas.Dx()/2, canvas.Min.Y+canvas.Dy()/2
	z := max(1, ed.Zoom)
	sx, sy, ok1 := ed.SelectedTileCoords(cx-canvas.Min.X, cy-canvas.Min.Y)
	ex, ey, ok2 := ed.SelectedTileCoords(cx-canvas.Min.X+3*16*z, cy-canvas.Min.Y+2*16*z)
	if !ok1 || !ok2 {
		t.Fatal("tile coords outside level")
	}
	h.dragButton(cx, cy, cx+3*16*z, cy+2*16*z, pointer.ButtonPrimary)
	if !a.selection.Active {
		t.Fatal("drag selection inactive")
	}
	x1, y1, x2, y2 := a.selection.Normalized()
	if x1 != min(sx, ex) || x2 != max(sx, ex) || y1 != min(sy, ey) || y2 != max(sy, ey) {
		t.Fatalf("drag selection %d,%d..%d,%d want %d,%d..%d,%d", x1, y1, x2, y2, min(sx, ex), min(sy, ey), max(sx, ex), max(sy, ey))
	}
	a.selection = level.Selection{}
	h.click(cx, cy)
	if a.selection.Active {
		t.Fatalf("click created a selection %v", a.selection)
	}
}

func TestSetshapeChrome(t *testing.T) {
	a := New(nil)
	a.openUtility(KindSetshape, "Setshape2")
	img := renderTo(t, a, "setshape-chrome")
	get := func(name string) image.Rectangle {
		v, ok := ui.DebugRects()[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	box := get("setshape.box")
	if box.Min.X != 0 || box.Max.X != 1200 || box.Max.Y != 800 {
		t.Fatalf("box %v want full tab body", box)
	}
	picker := get("setshape.picker")
	if picker.Dx() != 36 || picker.Min.X != box.Min.X+1 || picker.Max.Y != box.Max.Y-1 {
		t.Fatalf("picker %v box %v", picker, box)
	}
	canvas := get("setshape.canvas")
	if canvas.Min.X != picker.Max.X || canvas.Max.X != box.Max.X-1 || canvas.Min.Y != box.Min.Y+35 {
		t.Fatalf("canvas %v box %v", canvas, box)
	}
	sw2 := get("setshape.swatch:2")
	sw3 := get("setshape.swatch:3")
	if sw2.Dx() != 28 || sw2.Min.X != picker.Min.X+3 || sw2.Min.Y != picker.Min.Y+3 {
		t.Fatalf("swatch %v picker %v", sw2, picker)
	}
	if sw3.Min.Y-sw2.Max.Y != 2 {
		t.Fatalf("swatch gap %d", sw3.Min.Y-sw2.Max.Y)
	}
	gen := get("ssGenerate")
	clear := get("ssClear")
	imp := get("ssImport")
	cut := get("ssCut")
	pencil := get("ssPencil")
	eraser := get("ssEraser")
	if clear.Min != image.Pt(box.Min.X+94, box.Min.Y+6) || clear.Dx() != 58 || clear.Dy() != 22 {
		t.Fatalf("clear %v box %v", clear, box)
	}
	if imp.Min != image.Pt(box.Min.X+158, box.Min.Y+6) || imp.Dx() != 63 || imp.Dy() != 22 {
		t.Fatalf("import %v box %v", imp, box)
	}
	if gen.Min != image.Pt(box.Min.X+9, box.Min.Y+6) || gen.Dy() != 22 || gen.Dx() < 78 || gen.Dx() > 80 {
		t.Fatalf("generate button %v box %v", gen, box)
	}
	if cut.Min.X != box.Min.X+324 || cut.Dx() < 88 || cut.Dx() > 91 {
		t.Fatalf("cut button %v", cut)
	}
	if pencil.Min.X != box.Min.X+431 || pencil.Min.Y != box.Min.Y+5 || pencil.Dx() < 37 || pencil.Dx() > 39 || pencil.Dy() != 25 {
		t.Fatalf("pencil button %v", pencil)
	}
	if eraser.Min.X != box.Min.X+475 || eraser.Min.Y != box.Min.Y+4 || eraser.Dx() != 42 || eraser.Dy() != 26 {
		t.Fatalf("eraser button %v", eraser)
	}
	px := img.RGBAAt(canvas.Min.X+8, canvas.Min.Y+8)
	if px.R != 0x32 || px.G != 0x32 || px.B != 0x32 {
		t.Fatalf("canvas bg %v want #323232", px)
	}
	edge := img.RGBAAt(box.Max.X-1, box.Min.Y+120)
	if edge.R != 0x3a || edge.G != 0x3a || edge.B != 0x3a {
		t.Fatalf("right edge %v want #3a3a3a", edge)
	}
}

func TestSetshapeDialogs(t *testing.T) {
	a := New(nil)
	a.openUtility(KindSetshape, "Setshape2")
	s := &a.tool.setshape
	s.W, s.H = 64, 64
	s.Zoom = 1
	s.Tiles = make([]int, s.W*s.H)
	s.Tiles[0] = 22
	s.Tiles[65] = 22
	s.Indent = 1
	s.Output = setshapeOutput(s)
	s.ShowSetimg = true
	renderTo(t, a, "setshape-setimg")
	get := func(name string) image.Rectangle {
		v, ok := ui.DebugRects()[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	if d := get("ssSetimgDialog"); d.Min != (image.Pt(390, 218)) || d.Dx() != 420 || d.Dy() != 363 {
		t.Fatalf("setimg dialog %v", d)
	}
	if ed := get("ssSetimgEditor"); ed.Dx() != 390 || ed.Dy() != 260 {
		t.Fatalf("setimg editor %v", ed)
	}
	if b := get("ssCutCopy"); b.Dx() != 55 || b.Dy() != 22 {
		t.Fatalf("copy button %v", b)
	}
	if b := get("ssCutClose"); b.Dx() != 58 || b.Max.X != get("ssSetimgDialog").Max.X-13 {
		t.Fatalf("close button %v", b)
	}
	s.ShowSetimg = false
	s.ShowOutput = true
	renderTo(t, a, "setshape-output")
	if d := get("ssOutputDialog"); d.Min != (image.Pt(250, 205)) || d.Dx() != 700 || d.Dy() != 390 {
		t.Fatalf("output dialog %v", d)
	}
	if ed := get("ssOutputEditor"); ed.Dx() != 670 || ed.Dy() != 260 {
		t.Fatalf("output editor %v", ed)
	}
	s.ShowOutput = false
	s.ShowImport = true
	renderTo(t, a, "setshape-import")
	if d := get("ssImportDialog"); d.Min != (image.Pt(350, 215)) || d.Dx() != 500 || d.Dy() != 369 {
		t.Fatalf("import dialog %v", d)
	}
	if ed := get("ssImportEditor"); ed.Dx() != 470 || ed.Dy() != 260 {
		t.Fatalf("import editor %v", ed)
	}
	s.ShowImport = false
	s.ShowSetimgName = true
	renderTo(t, a, "setshape-namecut")
	if _, ok := ui.DebugRects()["ssNameDialog"]; !ok {
		t.Fatal("name cut dialog not marked")
	}
	if d := get("ssNameDialog"); d.Min != (image.Pt(440, 335)) || d.Dx() != 320 || d.Dy() != 129 {
		t.Fatalf("name dialog %v", d)
	}
}

func TestGaniCanvasClipping(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/carrypeople.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("carrypeople.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	_, gv, _ := a.activeGani()
	gv.frame, gv.dir, gv.zoom = 0, 2, 6
	img := renderTo(t, a, "gani-canvas-clip")
	v, ok := ui.DebugRects()["gani.canvas"]
	if !ok {
		t.Fatal("gani canvas not marked")
	}
	canvas := image.Rect(v[0], v[1], v[2], v[3])
	if canvas.Min.Y < 12 {
		t.Fatalf("canvas rect %v", canvas)
	}
	c := img.RGBAAt(canvas.Min.X+canvas.Dx()/2, canvas.Min.Y-6)
	if int(c.R)+int(c.G)+int(c.B) > 240 {
		t.Fatalf("sprite painted above canvas: %v", c)
	}
}
