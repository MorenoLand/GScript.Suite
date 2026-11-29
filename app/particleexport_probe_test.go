package app

import (
	"bytes"
	"fmt"
	"image/color"
	"image/gif"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/particle"
)

func TestParticleExportProbe(t *testing.T) {
	cfg := particle.Presets[1]
	frames, err := renderParticleFrames(cfg, 320, 240, 30, 0.5, color.NRGBA{}, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 15 {
		t.Fatalf("frames %d", len(frames))
	}
	nz := 0
	for _, f := range frames {
		if f.img == nil {
			continue
		}
		for i := 3; i < len(f.img.Pix); i += 4 {
			if f.img.Pix[i] > 8 {
				nz++
			}
		}
	}
	if nz == 0 {
		t.Fatal("no visible particle pixels")
	}
	gifData, err := encodeGIF(frames, 30)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(gifData))
	if err != nil || len(g.Image) != len(frames) {
		t.Fatalf("gif %d %v", len(g.Image), err)
	}
	pngData, err := encodeAPNG(frames, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pngData, []byte{137, 80, 78, 71}) {
		t.Fatal("bad png")
	}
	if !bytes.Contains(pngData, []byte("acTL")) {
		t.Fatal("missing acTL")
	}
	fmt.Println("gif", len(gifData), "apng", len(pngData), "alpha", nz)
}
