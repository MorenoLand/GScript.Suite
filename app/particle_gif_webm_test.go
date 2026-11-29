package app

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"os"
	"testing"
)

func TestParticleGIFWebMExport(t *testing.T) {
	const w, h = 64, 48
	frames := make([]peFrame, 4)
	for i := range frames {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				img.SetRGBA(x, y, color.RGBA{R: 0x40, G: uint8(0x40 + i*0x20), B: 0x80, A: 0xff})
			}
		}
		frames[i] = peFrame{rect: img.Bounds(), img: img}
	}
	gifData, err := encodeGIF(frames, 20)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(gifData))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != len(frames) || g.Image[0].Bounds().Dx() != w || g.Image[0].Bounds().Dy() != h {
		t.Fatalf("gif frames=%d bounds=%v", len(g.Image), g.Image[0].Bounds())
	}
	_ = os.MkdirAll("../build", 0o755)
	if err := os.WriteFile("../build/particle-export.gif", gifData, 0o644); err != nil {
		t.Fatal(err)
	}
	webm, err := encodeWebM(frames, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(webm) < 128 || !bytes.HasPrefix(webm, []byte{0x1a, 0x45, 0xdf, 0xa3}) {
		t.Fatalf("bad webm size=%d", len(webm))
	}
	if err := os.WriteFile("../build/particle-export.webm", webm, 0o644); err != nil {
		t.Fatal(err)
	}
}
