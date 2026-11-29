package levelfmt

import (
	"math"
	"testing"
)

func TestGMapTerrainMatchesReference(t *testing.T) {
	source := "GRMAP001\nWIDTH 3\nHEIGHT 2\nTILESET picso.png\nLEVELNAMES\n\"m_00-00.nw\",\"m_01-00.nw\",\"m_02-00.nw\",\n\"m_00-01.nw\",\"m_01-01.nw\",\"m_02-01.nw\"\nLEVELNAMESEND\n"
	g, err := ParseGMap([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if string(g.SaveText()) != source {
		t.Fatal("map without terrain was rewritten")
	}
	g.MapSeed, g.MapHeight, g.MapChaos, g.LevelHeight, g.LevelChaos = 7, 4, 0.6, 0, 0.6
	g.Regenerate(true)
	want := "GRMAP001\nWIDTH 3\nHEIGHT 2\nGENSEED 7\nGENBASE 0\nGENEVENBORDERS false\nGENHEIGHT 4\nGENCHAOS 0.6\nLEVHEIGHT 1.7800739404916546\nLEVCHAOS 0.6\nTILESET picso.png\nLEVELNAMES\n\"m_00-00.nw\",\"m_01-00.nw\",\"m_02-00.nw\",\n\"m_00-01.nw\",\"m_01-01.nw\",\"m_02-01.nw\"\nLEVELNAMESEND\nHEIGHTMAP\n0,-3,0,0\n-4,-6,-7,-3\n0,-2,-1,0\nHEIGHTMAPEND\nRANDOMSEEDS\n1785601504,993350907,1491922590\n1385601380,800889068,1419945242\nRANDOMSEEDSEND\n"
	if got := string(g.SaveText()); got != want {
		t.Fatalf("saved text:\n%s", got)
	}
	sum := 0.0
	for _, level := range g.levels {
		for i, v := range level {
			sum += v * float64(i%97+1)
		}
	}
	if math.Abs(sum+4288344.380197929) > 1e-6 {
		t.Fatalf("level fields sum %v", sum)
	}
	if got := g.MemberHeight(1, 0, 104, 532); math.Abs(got+4.105056750768048) > 1e-9 {
		t.Fatalf("interpolated height %v", got)
	}
	back, err := ParseGMap(g.SaveText())
	if err != nil || string(back.SaveText()) != want || back.Modified {
		t.Fatalf("round trip %v", err)
	}
}

func TestGMapGenerateRoundTrip(t *testing.T) {
	g := &GMap{Width: 4, Height: 4, MapSeed: 12345, BaseHeight: 8, MapHeight: 32, MapChaos: 0.6, EvenBorders: true, Raw: []byte("GRMAP001\nWIDTH 4\nHEIGHT 4\n")}
	g.Ensure()
	if len(g.HeightMap) != 25 {
		t.Fatalf("heightmap len %d", len(g.HeightMap))
	}
	if len(g.RandomSeeds) != 16 {
		t.Fatalf("seeds len %d", len(g.RandomSeeds))
	}
	if len(g.MemberNames) != 16 {
		t.Fatalf("members len %d", len(g.MemberNames))
	}
	data := g.SaveText()
	back, err := ParseGMap(data)
	if err != nil {
		t.Fatal(err)
	}
	if back.Width != g.Width || back.Height != g.Height || back.MapSeed != g.MapSeed {
		t.Fatalf("header mismatch: %+v", back)
	}
	for i := range g.HeightMap {
		if back.HeightMap[i] != g.HeightMap[i] {
			t.Fatalf("height %d differs: %v != %v", i, back.HeightMap[i], g.HeightMap[i])
		}
	}
	if len(back.MemberNames) != len(g.MemberNames) {
		t.Fatalf("member names mismatch")
	}
}

func TestGMapMemberName(t *testing.T) {
	g := &GMap{Width: 4, Height: 4, Generated: "world_a.nw"}
	g.EnsureMemberNames()
	if g.MemberNames[0] != "world_a-1.nw" {
		t.Fatalf("member name %q", g.MemberNames[0])
	}
}
