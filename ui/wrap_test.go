package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestWrapFastOldBreaks(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now()}
	f := FontsDefault()
	// These break points were measured from the old HTML build at 536px.
	cases := []struct {
		text  string
		lines []string
	}{
		{
			"Particle Emulator supports advancetime(seconds), removemodifiers(), removeparticles() and isfrozen, and exposes emittedparticles and currentparticlecount",
			[]string{
				"Particle Emulator supports advancetime(seconds), removemodifiers(), removeparticles()",
				"and isfrozen, and exposes emittedparticles and currentparticlecount",
			},
		},
		{
			"Tileset persists when switching tabs \u2014 levels with default tileset inherit the combo selection",
			[]string{"Tileset persists when switching tabs \u2014 levels with default tileset inherit the combo selection"},
		},
	}
	for _, tc := range cases {
		got := f.WrapFast(gtx, tc.text, 12, "chevyray", 536)
		if len(got) != len(tc.lines) {
			t.Fatalf("got %d lines, want %d: %q", len(got), len(tc.lines), got)
		}
		for i := range got {
			if got[i] != tc.lines[i] {
				t.Fatalf("line %d = %q, want %q", i, got[i], tc.lines[i])
			}
		}
	}
}

func TestWrapFastChangelogTiming(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now()}
	f := FontsDefault()
	data, err := assets.Changelog()
	if err != nil {
		t.Skip(err)
	}
	var entries []struct {
		Changes []string `json:"changes"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	lines := 0
	var counts []int
	for _, e := range entries {
		for _, ch := range e.Changes {
			n := len(f.WrapFast(gtx, ch, 12, "chevyray", 536))
			counts = append(counts, n)
			lines += n
		}
	}
	t.Logf("wrapped %d entries in %v (%d lines)", len(entries), time.Since(start), lines)
	if lines != 625 {
		t.Fatalf("changelog wraps to %d lines, want 625", lines)
	}
	if data, err := json.Marshal(counts); err == nil {
		_ = os.WriteFile(filepath.Join("..", "build", "new-linecounts.json"), data, 0o644)
	}
}
