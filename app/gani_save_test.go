package app

import (
	"bytes"
	"image/color"
	"image/gif"
	"math"
	"os"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
)

func TestGaniSaveAndExportPipeline(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll("../build", 0o755)
	path := "../build/ui-save-test.gani"
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("ui-save-test.gani", data, path); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	an, _, doc := a.activeGani()
	sp := an.ResolvePiece(an.Frames[0].Dirs[2][3])
	sp.Rotation = 33
	sp.XScale = 1.3
	sp.YScale = 0.9
	a.markGaniDirty(doc)
	a.saveActive()
	if doc.GaniPath != path || doc.GaniDirty {
		t.Fatalf("save state path=%q dirty=%v", doc.GaniPath, doc.GaniDirty)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := gani.Parse(saved)
	if err != nil {
		t.Fatal(err)
	}
	got := b.Sprites[sp.Index]
	if math.Abs(got.Rotation-sp.Rotation) > 1e-6 || math.Abs(got.XScale-sp.XScale) > 1e-6 {
		t.Fatalf("saved transform rot=%g sx=%g", got.Rotation, got.XScale)
	}
	if err := a.OpenPath(path); err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("reopened.gani", saved, path); err != nil {
		t.Fatal(err)
	}
	frames, delays, err := renderGaniExportFrames(b, 2, 2, 4, color.NRGBA{}, true)
	if err != nil {
		t.Fatal(err)
	}
	gifData, err := encodeGanGIF(frames, delays, true)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(gifData))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != len(b.Frames) {
		t.Fatalf("gif frames %d", len(g.Image))
	}
	if err := os.WriteFile("../build/ui-export.gif", gifData, 0o644); err != nil {
		t.Fatal(err)
	}
	webm, err := encodeGanWebM(frames, delays)
	if err != nil {
		t.Fatal(err)
	}
	if len(webm) < 1024 {
		t.Fatalf("webm too small %d", len(webm))
	}
	if err := os.WriteFile("../build/ui-export.webm", webm, 0o644); err != nil {
		t.Fatal(err)
	}
}
