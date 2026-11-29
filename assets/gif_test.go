package assets

import (
	"bytes"
	"image"
	"testing"
)

func TestGIFDecodeAndFrameAdvance(t *testing.T) {
	anim, err := GIF("images/bluelampani2.gif")
	if err != nil {
		t.Fatal(err)
	}
	if len(anim.Frames) < 2 {
		t.Fatalf("frames %d", len(anim.Frames))
	}
	if len(anim.Delays) != len(anim.Frames) {
		t.Fatalf("delays %d frames %d", len(anim.Delays), len(anim.Frames))
	}
	if anim.Delays[0] <= 0 {
		t.Fatalf("delay %d", anim.Delays[0])
	}
	if got := anim.FrameAt(0); got != 0 {
		t.Fatalf("frame at 0 = %d", got)
	}
	if got := anim.FrameAt(float64(anim.Delays[0])); got != 1 {
		t.Fatalf("frame after delay = %d", got)
	}
	f0, f1 := anim.Frames[0], anim.Frames[1]
	if bytes.Equal(f0.(*image.RGBA).Pix, f1.(*image.RGBA).Pix) {
		t.Fatal("frame 1 identical to frame 0")
	}
}
