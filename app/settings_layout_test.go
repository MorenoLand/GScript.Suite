package app

import (
	"image"
	"testing"

	"gioui.org/io/key"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestSettingsDialogMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.showSettings = true
	a.settingsTab = 0
	renderToSize(t, a, "settings-general-575x736", 575, 736)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	box := get("settings.box")
	title := get("settings.title")
	panel := get("settings.panel")
	footer := get("settings.footer")
	g, ctab, kb := get("settings.tab:General"), get("settings.tab:Canvas"), get("settings.tab:Keybinds")
	if box.Dx() != 400 || box.Dy() != 589 {
		t.Fatalf("settings box %v", box)
	}
	if title.Min != box.Min.Add(image.Pt(2, 2)) || title.Max.X != box.Max.X-2 || title.Dy() != 38 {
		t.Fatalf("settings title %v box %v", title, box)
	}
	if g.Dx() != 77 || ctab.Dx() != 77 || kb.Dx() != 86 || g.Dy() != 36 {
		t.Fatalf("tabs %v %v %v", g, ctab, kb)
	}
	if kb.Max.X != box.Max.X-2 || g.Min.X != kb.Max.X-86-77-77 {
		t.Fatalf("tab x %v %v %v box %v", g, ctab, kb, box)
	}
	if panel.Min != box.Min.Add(image.Pt(22, 40)) || panel.Max.X != box.Max.X-22 {
		t.Fatalf("settings panel %v box %v", panel, box)
	}
	if footer.Min.X != box.Min.X+2 || footer.Max.X != box.Max.X-2 || footer.Min.Y != box.Max.Y-91 {
		t.Fatalf("settings footer %v box %v", footer, box)
	}
	def, reset := get("settingsDefaults"), get("settingsReset")
	cancel, ok := get("settingsCancel"), get("settingsOK")
	if def.Dx() != 174 || def.Dy() != 24 || def.Min.Y != footer.Min.Y+17 {
		t.Fatalf("defaults %v footer %v", def, footer)
	}
	if reset.Dx() != 174 || reset.Dy() != 24 || reset.Min.Y != footer.Min.Y+17 || reset.Min.X != def.Max.X+8 {
		t.Fatalf("reset %v defaults %v", reset, def)
	}
	if cancel.Dx() != 174 || ok.Dx() != 174 || cancel.Min.Y != ok.Min.Y || cancel.Min.Y != footer.Min.Y+45 {
		t.Fatalf("cancel %v ok %v footer %v", cancel, ok, footer)
	}
	font := get("dd:settingsFont")
	if font.Min.Y != panel.Min.Y+42 || font.Dy() != 30 || font.Max.X != panel.Max.X-18 {
		t.Fatalf("font select %v panel %v", font, panel)
	}
	first := get("settings.check:settingsSwapKeys")
	last := get("settings.check:settingsShowPlaceholders")
	if first.Min != image.Pt(panel.Min.X, panel.Min.Y+370) {
		t.Fatalf("first check %v panel %v", first, panel)
	}
	if last.Min.Y-first.Min.Y != 7*26 {
		t.Fatalf("check spacing first %v last %v", first, last)
	}
}

func TestSettingsCanvasTab(t *testing.T) {
	a := New(nil)
	a.showSettings = true
	a.settingsTab = 1
	renderToSize(t, a, "settings-canvas-575x736", 575, 736)
	r := ui.DebugRects()
	if _, ok := r["settings.panel.canvas"]; !ok {
		t.Fatal("canvas panel not marked")
	}
	if _, ok := r["settings.selColor"]; !ok {
		t.Fatal("selection color well not marked")
	}
}

func TestSettingsKeybindsGeometry(t *testing.T) {
	a := New(nil)
	a.showSettings = true
	a.settingsTab = 2
	renderToSize(t, a, "settings-keybinds-575x736", 575, 736)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	panel := get("settings.panel")
	header := get("settings.kb.header")
	key := get("settings.kb:0")
	if header.Min != panel.Min.Add(image.Pt(0, 16)) || header.Dy() != 18 {
		t.Fatalf("keybind header %v panel %v", header, panel)
	}
	if key.Dx() != 72 || key.Dy() != 18 || key.Max.X != panel.Max.X-18 {
		t.Fatalf("keybind key %v panel %v", key, panel)
	}
}

func TestKeybindListAndRebind(t *testing.T) {
	a := New(nil)
	if len(a.keybinds) != 19 {
		t.Fatalf("keybind count %d", len(a.keybinds))
	}
	if a.keybinds[0].action != "Save" || a.keybinds[0].key != "Ctrl+s" {
		t.Fatalf("first keybind %+v", a.keybinds[0])
	}
	if a.keybinds[18].action != "Settings" || a.keybinds[18].key != "F2" {
		t.Fatalf("last keybind %+v", a.keybinds[18])
	}
	a.keybindCapture = "Undo"
	a.handleKey(key.Event{Name: "U", Modifiers: key.ModShortcut, State: key.Press})
	if got := a.keybinds[2]; got.key != "Ctrl+u" {
		t.Fatalf("rebound undo %+v", got)
	}
	if a.keybindCapture != "" {
		t.Fatal("capture not cleared")
	}
	a.resetKeybind("Undo")
	if got := a.keybinds[2]; got.key != "Ctrl+z" {
		t.Fatalf("reset undo %+v", got)
	}
	if a.staleGaniKey(key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Press}) {
		t.Fatal("default undo key marked stale")
	}
	a.assignKeybind("Undo", "Ctrl+u")
	if !a.staleGaniKey(key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Press}) {
		t.Fatal("old undo key still active after rebind")
	}
	a.resetKeybind("Undo")
}

func TestKeybindRouting(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	_, gv, _ := a.activeGani()
	gv.zoom = 1
	a.handleKey(key.Event{Name: "+", State: key.Press})
	if gv.zoom != 2 {
		t.Fatalf("zoom in -> %v", gv.zoom)
	}
	a.handleKey(key.Event{Name: "-", State: key.Press})
	if gv.zoom != 1 {
		t.Fatalf("zoom out -> %v", gv.zoom)
	}
	for range 20 {
		a.handleKey(key.Event{Name: "-", State: key.Press})
	}
	if gv.zoom != 0.25 {
		t.Fatalf("minimum zoom -> %v", gv.zoom)
	}
	gv.zoom = 1
	gv.frame = 0
	a.handleKey(key.Event{Name: ".", State: key.Press})
	if gv.frame != 1 {
		t.Fatalf("next frame -> %d", gv.frame)
	}
	a.handleKey(key.Event{Name: ",", State: key.Press})
	if gv.frame != 0 {
		t.Fatalf("prev frame -> %d", gv.frame)
	}
	a.handleKey(key.Event{Name: key.NameF2, State: key.Press})
	if !a.showSettings {
		t.Fatal("F2 did not open settings")
	}
	a.showSettings = false
	a.handleKey(key.Event{Name: "Z", Modifiers: key.ModAlt, State: key.Press})
	if !gv.panelsHidden {
		t.Fatal("Alt+z did not hide panels")
	}
	a.handleKey(key.Event{Name: "Z", Modifiers: key.ModAlt, State: key.Press})
	if gv.panelsHidden {
		t.Fatal("Alt+z did not restore panels")
	}
}

func TestSwapKeys(t *testing.T) {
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
	if len(an.Frames[0].Dirs[2]) == 0 {
		t.Fatal("walk.gani dir 2 has no pieces")
	}
	gv.dir = 2
	a.handleKey(key.Event{Name: "W", State: key.Press})
	if gv.dir != 0 {
		t.Fatalf("W direction -> %d", gv.dir)
	}
	gv.dir = 2
	gv.pieceSelSet = map[int]bool{0: true}
	gv.pieceSel = 0
	x0 := an.Frames[0].Dirs[2][0].XOffset
	a.handleKey(key.Event{Name: key.NameRightArrow, State: key.Press})
	if got := an.Frames[0].Dirs[2][0].XOffset; got != x0+1 {
		t.Fatalf("arrow move x %d want %d", got, x0+1)
	}
	a.swapKeys = true
	gv.dir = 1
	a.handleKey(key.Event{Name: key.NameRightArrow, State: key.Press})
	if gv.dir != 3 {
		t.Fatalf("swapped arrow direction -> %d", gv.dir)
	}
	gv.dir = 2
	gv.pieceSelSet = map[int]bool{0: true}
	gv.pieceSel = 0
	x0 = an.Frames[0].Dirs[2][0].XOffset
	a.handleKey(key.Event{Name: "D", State: key.Press})
	if got := an.Frames[0].Dirs[2][0].XOffset; got != x0+1 {
		t.Fatalf("WASD move x %d want %d", got, x0+1)
	}
}
