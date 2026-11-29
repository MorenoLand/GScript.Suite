package app

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"os"
	"testing"
)

func TestParticleAPNGExport(t *testing.T) {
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
	data, err := encodeAPNG(frames, 20)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll("../build", 0o755)
	if err := os.WriteFile("../build/particle-export.png", data, 0o644); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte{137, 80, 78, 71, 13, 10, 26, 10}) {
		t.Fatal("not a PNG/APNG")
	}
	var gotW, gotH, gotFrames uint32
	pos := 8
	for pos+12 <= len(data) {
		n := int(binary.BigEndian.Uint32(data[pos:]))
		typ := string(data[pos+4 : pos+8])
		body := data[pos+8 : pos+8+n]
		switch typ {
		case "IHDR":
			gotW = binary.BigEndian.Uint32(body[0:])
			gotH = binary.BigEndian.Uint32(body[4:])
		case "acTL":
			gotFrames = binary.BigEndian.Uint32(body[0:])
		}
		pos += 12 + n
	}
	if gotW != w || gotH != h || gotFrames != uint32(len(frames)) {
		t.Fatalf("APNG %dx%d frames=%d, want %dx%d frames=%d", gotW, gotH, gotFrames, w, h, len(frames))
	}
}
