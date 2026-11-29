package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSetshapeDroppedImage(t *testing.T) {
	dir := filepath.Join("..", "build", "setshape-drop")
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "drop.png")
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.NRGBA{R: 0x20, G: 0x80, B: 0x40, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
	a := New(nil)
	a.docs[a.active].Kind = KindSetshape
	a.HandleDroppedPath(path)
	a.processUIQueue()
	bg := a.tool.setshape.Background
	if bg == nil || bg.Bounds().Dx() != 4 || bg.Bounds().Dy() != 4 {
		t.Fatalf("background %v", bg)
	}
	if a.tool.setshape.BGName != "drop.png" {
		t.Fatalf("name %q", a.tool.setshape.BGName)
	}
}
