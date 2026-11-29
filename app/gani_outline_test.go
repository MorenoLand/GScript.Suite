package app

import (
	"image"
	"math"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
)

func referencePieceCorners(an *gani.Animation, p gani.Piece) ([4]image.Point, bool) {
	sp := an.ResolvePiece(p)
	if sp == nil {
		return [4]image.Point{}, false
	}
	zoom, sx, sy := 1.0, 1.0, 1.0
	if sp.Zoom > 0 {
		zoom = sp.Zoom
	}
	if sp.XScale != 0 {
		sx = sp.XScale
	}
	if sp.YScale != 0 {
		sy = sp.YScale
	}
	cx := float64(p.XOffset) + float64(sp.Width)/2
	cy := float64(p.YOffset) + float64(sp.Height)/2
	angle := sp.Rotation * math.Pi / 180
	cos, sin := math.Cos(angle), math.Sin(angle)
	local := [4][2]float64{{-float64(sp.Width) / 2, -float64(sp.Height) / 2}, {float64(sp.Width) / 2, -float64(sp.Height) / 2}, {float64(sp.Width) / 2, float64(sp.Height) / 2}, {-float64(sp.Width) / 2, float64(sp.Height) / 2}}
	var out [4]image.Point
	for i, l := range local {
		dx, dy := l[0]*zoom*sx, l[1]*zoom*sy
		out[i] = image.Pt(int(math.Round(cx+dx*cos-dy*sin)), int(math.Round(cy+dx*sin+dy*cos)))
	}
	return out, true
}

func TestGaniPieceOutlineMatchesReference(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	an, err := gani.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	var piece *gani.Piece
	for fi := range an.Frames {
		for d := 0; d < 4 && piece == nil; d++ {
			if len(an.Frames[fi].Dirs[d]) > 0 {
				piece = &an.Frames[fi].Dirs[d][0]
			}
		}
		if piece != nil {
			break
		}
	}
	if piece == nil {
		t.Fatal("walk.gani has no pieces")
	}
	check := func(label string) {
		t.Helper()
		got, _, ok := ganiPieceGeometry(an, piece, 0, 0, 1)
		want, ok2 := referencePieceCorners(an, *piece)
		if !ok || !ok2 {
			t.Fatalf("%s: no geometry", label)
		}
		for i := range want {
			dx, dy := got[i].X-want[i].X, got[i].Y-want[i].Y
			if dx < -1 || dx > 1 || dy < -1 || dy > 1 {
				t.Fatalf("%s corner %d got %v want %v", label, i, got[i], want[i])
			}
		}
	}
	check("identity")
	sp := an.Sprites[piece.SpriteIndex]
	if sp == nil {
		t.Fatal("piece sprite missing")
	}
	clone := *sp
	clone.Rotation, clone.XScale, clone.YScale, clone.Zoom = 37, 1.3, 0.8, 1
	an.Sprites[piece.SpriteIndex] = &clone
	check("rotated")
}
