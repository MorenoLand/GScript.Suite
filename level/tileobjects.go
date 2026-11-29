package level

import (
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

type TileObject struct {
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Tiles  [][]int `json:"tiles"`
}

type TileObjectGroup map[string]*TileObject

type TileObjectSet map[string]TileObjectGroup

type TileObjectLibrary struct {
	Groups      TileObjectSet
	GroupOrder  []string
	ObjectOrder map[string][]string
}

const gobAlpha = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func decodeGOB(a, b byte) int {
	ia := strings.IndexByte(gobAlpha, a)
	ib := strings.IndexByte(gobAlpha, b)
	if ia < 0 || ib < 0 {
		return -1
	}
	g := ia*64 + ib
	if g == 2047 {
		return -1
	}
	strip := g / 512
	within := g % 512
	ttx := strip*16 + within%16
	tty := within / 16
	return tty*128 + ttx
}

func ParseTileObjectLibrary(text string) *TileObjectLibrary {
	set := TileObjectSet{}
	lib := &TileObjectLibrary{Groups: set, ObjectOrder: map[string][]string{}}
	group := "Standard"
	set[group] = TileObjectGroup{}
	lib.GroupOrder = append(lib.GroupOrder, group)
	var obj *TileObject
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "#GROUP "):
			group = strings.TrimSpace(line[7:])
			if set[group] == nil {
				set[group] = TileObjectGroup{}
				lib.GroupOrder = append(lib.GroupOrder, group)
			}
		case strings.HasPrefix(line, "OBJECT "):
			p := strings.Fields(line)
			if len(p) < 4 {
				obj = nil
				continue
			}
			w, _ := strconv.Atoi(p[1])
			h, _ := strconv.Atoi(p[2])
			name := strings.Join(p[3:], " ")
			obj = &TileObject{Width: w, Height: h}
			if set[group][name] == nil {
				lib.ObjectOrder[group] = append(lib.ObjectOrder[group], name)
			}
			set[group][name] = obj
		case line == "OBJECTEND":
			obj = nil
		case obj != nil && line != "" && !strings.HasPrefix(line, "GOBJSET"):
			row := make([]int, 0, len(line)/2)
			for i := 0; i+1 < len(line); i += 2 {
				row = append(row, decodeGOB(line[i], line[i+1]))
			}
			obj.Tiles = append(obj.Tiles, row)
		}
	}
	return lib
}

func ParseGOBJSET(text string) (TileObjectSet, []string) {
	lib := ParseTileObjectLibrary(text)
	return lib.Groups, lib.GroupOrder
}

func BuiltinTileObjects() (*TileObjectLibrary, error) {
	data, err := assets.Read("tileobjects-default.js")
	if err != nil {
		return nil, err
	}
	text := string(data)
	i := strings.IndexByte(text, '`')
	j := strings.LastIndexByte(text, '`')
	if i < 0 || j <= i {
		return &TileObjectLibrary{Groups: TileObjectSet{}, ObjectOrder: map[string][]string{}}, nil
	}
	return ParseTileObjectLibrary(text[i+1 : j]), nil
}
