package levelfmt

import (
	"bytes"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestNWByteParity(t *testing.T) {
	data, _ := assets.Read("levels/onlinestartlocal.nw")
	lv, err := DecodeNW(data)
	if err != nil {
		t.Fatal(err)
	}
	src := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	out := lv.EncodeNW()
	if !bytes.Equal(src, out) {
		n := len(src)
		if len(out) < n {
			n = len(out)
		}
		i := 0
		for i < n && src[i] == out[i] {
			i++
		}
		t.Fatalf("byte mismatch at %d (len %d vs %d)\norig=%q\nout =%q", i, len(src), len(out), snippet(src, i), snippet(out, i))
	}
}

func snippet(b []byte, i int) string {
	lo := i - 40
	if lo < 0 {
		lo = 0
	}
	hi := i + 60
	if hi > len(b) {
		hi = len(b)
	}
	return string(b[lo:hi])
}
