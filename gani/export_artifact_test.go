package gani

import (
	"bytes"
	"image"
	"image/gif"
	"image/png"
	"math"
	"os"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestExportGIFArtifact(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	out, err := EncodeGIF(a, 2)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != len(a.Frames) {
		t.Fatalf("gif frames %d, animation frames %d", len(g.Image), len(a.Frames))
	}
	if len(g.Image) == 0 || g.Image[0].Bounds().Dx() < 32 || g.Image[0].Bounds().Dy() < 32 {
		t.Fatalf("gif bounds %v", g.Image[0].Bounds())
	}
	_ = os.MkdirAll("../build", 0o755)
	if err := os.WriteFile("../build/walk-export.gif", out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRotationScaleSaveRoundTrip(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	sp := a.ResolvePiece(a.Frames[0].Dirs[2][3])
	if sp == nil {
		t.Fatal("missing head piece")
	}
	sp.Rotation = 37.5
	sp.XScale = 1.25
	sp.YScale = 0.8
	sp.Zoom = 1.5
	before := RenderImage(a, 0, 2, 2)
	out := a.Encode()
	_ = os.MkdirAll("../build", 0o755)
	if err := os.WriteFile("../build/rotation-roundtrip.gani", out, 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	got := b.Sprites[sp.Index]
	if got == nil {
		t.Fatalf("sprite %d missing after round trip", sp.Index)
	}
	if math.Abs(got.Rotation-sp.Rotation) > 1e-6 || math.Abs(got.XScale-sp.XScale) > 1e-6 ||
		math.Abs(got.YScale-sp.YScale) > 1e-6 || math.Abs(got.Zoom-sp.Zoom) > 1e-6 {
		t.Fatalf("transform mismatch: got rot=%g sx=%g sy=%g zoom=%g, want rot=%g sx=%g sy=%g zoom=%g",
			got.Rotation, got.XScale, got.YScale, got.Zoom, sp.Rotation, sp.XScale, sp.YScale, sp.Zoom)
	}
	after := RenderImage(b, 0, 2, 2)
	if before.Bounds() != after.Bounds() {
		t.Fatalf("render bounds differ: %v vs %v", before.Bounds(), after.Bounds())
	}
	if !bytes.Equal(before.Pix, after.Pix) {
		t.Fatal("rendered pixels differ after save/parse round trip")
	}
}

func TestRenderImageRotation(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	sp := a.ResolvePiece(a.Frames[0].Dirs[2][3])
	if sp == nil {
		t.Fatal("missing head piece")
	}
	before := RenderImage(a, 0, 2, 1)
	sp.Rotation = 45
	sp.XScale = 1.4
	sp.YScale = 1.2
	after := RenderImage(a, 0, 2, 1)
	if after.Bounds() == before.Bounds() {
		t.Fatalf("rotated bounds unchanged: %v", after.Bounds())
	}
	alpha := 0
	for y := after.Bounds().Min.Y; y < after.Bounds().Max.Y; y++ {
		for x := after.Bounds().Min.X; x < after.Bounds().Max.X; x++ {
			if _, _, _, ac := after.At(x, y).RGBA(); ac > 0 {
				alpha++
			}
		}
	}
	if alpha == 0 {
		t.Fatal("rotated image empty")
	}
}

func TestExportRotatedArtifacts(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	sp := a.ResolvePiece(a.Frames[0].Dirs[2][3])
	sp.Rotation = 37.5
	sp.XScale = 1.25
	sp.YScale = 0.8
	sp.Zoom = 1.5
	first := RenderImage(a, 0, 2, 2)
	gifData, err := EncodeGIF(a, 2)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(gifData))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != len(a.Frames) || g.Image[0].Bounds() != first.Bounds() {
		t.Fatalf("gif %d frames bounds %v, render bounds %v", len(g.Image), g.Image[0].Bounds(), first.Bounds())
	}
	_ = os.MkdirAll("../build", 0o755)
	if err := os.WriteFile("../build/walk-export-rotated.gif", gifData, 0o644); err != nil {
		t.Fatal(err)
	}
	video := "../build/walk-export-rotated.webm"
	_ = os.Remove(video)
	if err := ExportVideo(a, video, "webm"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(video)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() < 1024 {
		t.Fatalf("rotated webm too small: %d", st.Size())
	}
	t.Logf("rotated bounds=%v gif=%d webm=%d", first.Bounds(), len(gifData), st.Size())
}

func TestRenderImageAttachments(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	before := RenderImage(a, 0, 2, 2)
	parent := a.Sprites[102]
	if parent == nil {
		t.Fatal("missing head sprite")
	}
	parent.Attached = []Attach{{Index: 12, Offset: image.Pt(40, 0)}}
	parent.Rotation = 25
	parent.XScale = 1.2
	after := RenderImage(a, 0, 2, 2)
	if after.Bounds() == before.Bounds() {
		t.Fatalf("attachment changed no bounds: %v", after.Bounds())
	}
	_ = os.MkdirAll("../build", 0o755)
	f, err := os.Create("../build/attachment-export.png")
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, after); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
}

func TestExportWebMArtifact(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	path := "../build/walk-export.webm"
	_ = os.MkdirAll("../build", 0o755)
	_ = os.Remove(path)
	if err := ExportVideo(a, path, "webm"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() < 1024 {
		t.Fatalf("webm too small: %d", st.Size())
	}
	head := make([]byte, 4)
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Read(head); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(head, []byte{0x1a, 0x45, 0xdf, 0xa3}) {
		t.Fatalf("not an EBML/WebM header: %x", head)
	}
	t.Logf("webm bytes=%d", st.Size())
}
