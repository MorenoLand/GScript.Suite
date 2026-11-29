package gani

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestSpriteEffects(t *testing.T) {
	mode := func(m int) *int { return &m }
	half := &[4]float64{1, 0.5, 0, 1}
	for _, c := range []struct {
		name string
		sp   Sprite
		want color.RGBA
	}{
		{"plain", Sprite{}, color.RGBA{200, 100, 50, 255}},
		{"lights", Sprite{Mode: mode(0), ColorEffect: half}, color.RGBA{210, 60, 10, 255}},
		{"tint", Sprite{Mode: mode(1), ColorEffect: half}, color.RGBA{200, 50, 0, 255}},
		{"erase", Sprite{Mode: mode(2)}, color.RGBA{}},
	} {
		out := image.NewRGBA(image.Rect(0, 0, 1, 1))
		out.SetRGBA(0, 0, color.RGBA{10, 10, 10, 255})
		src := color.NRGBA{200, 100, 50, 255}
		if kind, tint := c.sp.effect(); kind == effectNone {
			out.Set(0, 0, src)
		} else {
			compositeEffect(out, 0, 0, src, kind, tint)
		}
		if got := out.RGBAAt(0, 0); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestAttachOrderRoundTrip(t *testing.T) {
	a, err := Parse([]byte("GANI0001\nSPRITE 0 BODY 0 0 8 8\nSPRITE 1 BODY 0 0 8 8\nSPRITE 2 BODY 0 0 8 8\nSPRITE 3 BODY 0 0 8 8\nATTACHSPRITE 0 1 0 0\nATTACHSPRITE2 0 2 0 0\nATTACHSPRITE2 0 3 0 0\nANI\n0 0 0\n\nANIEND\n"))
	if err != nil {
		t.Fatal(err)
	}
	first := a.Encode()
	b, err := Parse(first)
	if err != nil || !bytes.Equal(first, b.Encode()) {
		t.Fatalf("attach order changed: %v\n%s", err, b.Encode())
	}
	if at := b.Sprites[0].Attached; len(at) != 3 || at[0].Index != 2 || at[1].Index != 3 || at[2].Index != 1 {
		t.Fatalf("order %+v", at)
	}
}
