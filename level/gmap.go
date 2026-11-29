package level

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/fsutil"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

// MemberSize is the width and height in tiles of one gmap member level.
const MemberSize = 64

// GMapCell is one member level of an open gmap; Level is nil when its file was not found.
type GMapCell struct {
	Name  string
	X, Y  int
	Level *levelfmt.Level
}

// File is the file name the member is stored under.
func (m GMapCell) File() string {
	if ext := strings.ToLower(filepath.Ext(m.Name)); ext == ".nw" || ext == ".graal" || ext == ".zelda" {
		return m.Name
	}
	return m.Name + ".nw"
}

func gmapLayout(gm *levelfmt.GMap) (cells []GMapCell, columns, rows int) {
	for y, row := range gm.Grid() {
		for x, name := range row {
			if name != "" {
				cells = append(cells, GMapCell{Name: name, X: x, Y: y})
			}
		}
		columns, rows = max(columns, len(row)), y+1
	}
	return cells, max(columns, gm.Width, 1), max(rows, gm.Height, 1)
}

func newGMapLevel(gm *levelfmt.GMap) (*levelfmt.Level, []GMapCell) {
	cells, columns, rows := gmapLayout(gm)
	lv := &levelfmt.Level{Width: columns * MemberSize, Height: rows * MemberSize, TilesetName: "pics1.png", SourceFormat: "nw"}
	lv.EnsureLayer(2)
	if gm.HasTerrain {
		lv.TilesetType, lv.TilesetName = 5, "picso.png"
	}
	if name := gm.Tileset(); name != "" {
		lv.TilesetName = name
	}
	return lv, cells
}

func (e *Editor) loadMembers(dir string) {
	e.merge(func(m GMapCell) *levelfmt.Level {
		path := filepath.Join(dir, m.File())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		sub, err := levelfmt.Decode(data, path)
		if err != nil {
			return nil
		}
		return sub
	})
}

// NewGMap opens a gmap whose member levels come from load instead of files beside it.
func NewGMap(text []byte, name string, load func(GMapCell) *levelfmt.Level) (*Editor, error) {
	e, err := loadGMapData(text, name)
	if err != nil {
		return nil, err
	}
	e.Path, e.Dirty = "", true
	e.merge(load)
	return e, nil
}

func (e *Editor) merge(load func(GMapCell) *levelfmt.Level) {
	for i := range e.Members {
		m := &e.Members[i]
		sub := load(*m)
		if sub == nil {
			continue
		}
		m.Level = sub
		for layer := 0; layer < min(3, len(sub.Layers)); layer++ {
			for y := range MemberSize {
				for x := range MemberSize {
					if tile := sub.GetTile(layer, x, y); tile >= 0 {
						e.Level.SetTile(layer, m.X*MemberSize+x, m.Y*MemberSize+y, tile)
					}
				}
			}
		}
		for _, o := range sub.Objects {
			o.X, o.Y = o.X+float64(m.X*MemberSize), o.Y+float64(m.Y*MemberSize)
			e.Level.AddObject(o)
		}
	}
	e.Touch()
}

// Member cuts one loaded member level out of the merged gmap level.
func (e *Editor) Member(index int) *levelfmt.Level {
	if index < 0 || index >= len(e.Members) || e.Members[index].Level == nil {
		return nil
	}
	m := e.Members[index]
	sub := *m.Level
	sub.Width, sub.Height, sub.TilesetName, sub.Layers, sub.Objects = MemberSize, MemberSize, e.Level.TilesetName, nil, nil
	ox, oy := m.X*MemberSize, m.Y*MemberSize
	for layer := range len(e.Level.Layers) {
		sub.EnsureLayer(layer)
		for y := range MemberSize {
			for x := range MemberSize {
				sub.SetTile(layer, x, y, e.Level.GetTile(layer, ox+x, oy+y))
			}
		}
	}
	for _, o := range e.Level.Objects {
		if o.X >= float64(ox) && o.X < float64(ox+MemberSize) && o.Y >= float64(oy) && o.Y < float64(oy+MemberSize) {
			o.X, o.Y = o.X-float64(ox), o.Y-float64(oy)
			sub.AddObject(o)
		}
	}
	return &sub
}

func (e *Editor) saveGMap() ([]byte, error) {
	for i, m := range e.Members {
		if sub := e.Member(i); sub != nil {
			if err := fsutil.WriteFile(filepath.Join(filepath.Dir(e.Path), m.File()), sub.Encode()); err != nil {
				return nil, err
			}
		}
	}
	data := e.GMap.SaveText()
	if err := fsutil.WriteFile(e.Path, data); err != nil {
		return nil, err
	}
	e.Dirty = false
	return data, nil
}
