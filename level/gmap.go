package level

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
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
	path  string
	saved []byte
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

// LoadMembers reads the member levels not loaded yet from beside the gmap, or else by file name from the working folder.
func (e *Editor) LoadMembers() {
	if e.GMap == nil || e.Path == "" {
		return
	}
	found := map[string]string{}
	loaded := func(m GMapCell) bool { return m.Level != nil }
	fresh := !slices.ContainsFunc(e.Members, loaded)
	e.merge(func(m GMapCell) *levelfmt.Level {
		path := filepath.Join(filepath.Dir(e.Path), m.File())
		if _, err := os.Stat(path); err != nil {
			if indexed, ok := assets.FindWorkspaceFile(m.File()); ok {
				path = indexed
			}
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		sub, err := levelfmt.Decode(data, path)
		if err != nil {
			return nil
		}
		found[m.Name] = path
		return sub
	})
	if i := slices.IndexFunc(e.Members, loaded); fresh && i >= 0 && e.GMap.Tileset() == "" && !e.GMap.HasTerrain {
		if sub := e.Members[i].Level; sub.TilesetName != e.TilesetName {
			e.TilesetName, e.Level.TilesetName, e.TilesetType, e.Level.TilesetType = sub.TilesetName, sub.TilesetName, sub.TilesetType, sub.TilesetType
			e.loadTileset()
		}
	}
	for i := range e.Members {
		if m := &e.Members[i]; found[m.Name] != "" {
			m.path, m.saved = found[m.Name], e.Member(i).Encode()
		}
	}
	e.source = e.Path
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
		if m.Level != nil {
			continue
		}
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
			o.Home, o.HomeX, o.HomeY = i+1, o.X, o.Y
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
		if e.owner(o) == index {
			o.X, o.Y = o.X-float64(ox), o.Y-float64(oy)
			sub.AddObject(o)
		}
	}
	return &sub
}

// owner is the member an object saves into: where it was loaded from until moved, then the member under it.
func (e *Editor) owner(o levelfmt.Object) int {
	if o.Home > 0 && o.X == o.HomeX && o.Y == o.HomeY {
		return o.Home - 1
	}
	for i, m := range e.Members {
		if x, y := o.X-float64(m.X*MemberSize), o.Y-float64(m.Y*MemberSize); m.Level != nil && x >= 0 && x < MemberSize && y >= 0 && y < MemberSize {
			return i
		}
	}
	return o.Home - 1
}

func (e *Editor) saveGMap() ([]byte, error) {
	members := slices.Clone(e.Members)
	for i := range members {
		m, sub := &members[i], e.Member(i)
		if sub == nil {
			continue
		}
		data, target := sub.Encode(), filepath.Join(filepath.Dir(e.Path), m.File())
		if e.Path == e.source && m.path != "" {
			if bytes.Equal(data, m.saved) {
				continue
			}
			target = m.path
		}
		if err := fsutil.WriteFile(target, data); err != nil {
			return nil, err
		}
		m.path, m.saved = target, data
	}
	data := e.GMap.SaveText()
	if old, err := os.ReadFile(e.Path); err != nil || !bytes.Equal(old, data) {
		if err := fsutil.WriteFile(e.Path, data); err != nil {
			return nil, err
		}
	}
	e.Members, e.source, e.Dirty = members, e.Path, false
	return data, nil
}
