package gani

import (
	"strings"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestParseBundledGanis(t *testing.T) {
	files := assets.ListFiles("ganis")
	n := 0
	for _, f := range files {
		if len(f) < 5 || f[len(f)-5:] != ".gani" {
			continue
		}
		data, err := assets.Read(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		a, err := Parse(data)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if len(a.Sprites) == 0 {
			t.Errorf("%s: no sprites", f)
		}
		if len(a.Frames) == 0 && !a.Movie {
			t.Errorf("%s: no frames", f)
		}
		n++
	}
	if n == 0 {
		t.Fatal("no ganis tested")
	}
	t.Logf("parsed %d ganis", n)
}

func TestAntialiasRotateProjectileLayerRoundTrip(t *testing.T) {
	raw := "SPRITE 0 SPRITES 0 0 32 32 shadow\n" +
		"ANTIALIAS\n" +
		"ROTATEPROJECTILE\n" +
		"LAYER 2\n" +
		"LOOP\n" +
		"ANI\n" +
		"0 0 0\n0 0 0\n0 0 0\n0 0 0\n" +
		"ANIEND\n"
	a, err := Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !a.Antialias || !a.RotateProjectile {
		t.Fatalf("flags not parsed: antialias=%v rotateProjectile=%v", a.Antialias, a.RotateProjectile)
	}
	if !a.HasLayer || a.Layer != 2 {
		t.Fatalf("layer not parsed: has=%v layer=%d", a.HasLayer, a.Layer)
	}
	enc := string(a.Encode())
	for _, want := range []string{"ANTIALIAS\n", "ROTATEPROJECTILE\n", "LAYER 2\n"} {
		if !strings.Contains(enc, want) {
			t.Errorf("encoded gani missing %q\n%s", want, enc)
		}
	}
}

func TestRawRoundTrip(t *testing.T) {
	data, err := assets.Read("ganis/def.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Encode()) == 0 {
		t.Fatal("empty encode")
	}
}
