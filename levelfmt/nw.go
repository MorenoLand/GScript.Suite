// Package levelfmt implements the NW text level format and the legacy binary
// level formats used by the editor.
package levelfmt

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	TileWidth   = 16
	TileHeight  = 16
	TilesPerRow = 128
)

// Layer is one tile layer. Tiles holds tile indices; -1 means empty.
type Layer struct {
	Tiles   []int
	Visible bool
}

// ObjectType identifies a level object.
type ObjectType string

const (
	ObjLink  ObjectType = "link"
	ObjSign  ObjectType = "sign"
	ObjChest ObjectType = "chest"
	ObjBaddy ObjectType = "baddy"
	ObjNPC   ObjectType = "npc"
)

// Object is a link, sign, chest, baddy or NPC.
type Object struct {
	X, Y float64
	Type ObjectType

	LayerIndex int

	NextLevel string
	Width     int
	Height    int
	NextX     string
	NextY     string
	NextLayer int

	ItemName  string
	SignIndex int
	BaddyType int
	Verses    [3]string
	Image     string
	Code      string
	Text      string

	// ID names the object while its level is open; it is not part of the level file.
	ID string

	// Home is the gmap member the object was loaded from, counted from 1, with HomeX and HomeY its position then.
	Home         int
	HomeX, HomeY float64
}

// Level is an editable Graal level.
type Level struct {
	Width, Height int
	Layers        []Layer
	Objects       []Object
	TilesetName   string
	TilesetType   int
	// Heights is the optional 9x9 terrain height map.
	Heights *[81]float64
	// SourceFormat is "nw", "graal" or "zelda".
	SourceFormat string
}

// NewLevel returns a blank 64x64 level with two layers.
func NewLevel() *Level {
	l := &Level{Width: 64, Height: 64, TilesetName: "pics1.png", SourceFormat: "nw"}
	l.Layers = append(l.Layers, l.NewLayer())
	return l
}

// NewLayer allocates an empty layer.
func (l *Level) NewLayer() Layer {
	t := make([]int, l.Width*l.Height)
	for i := range t {
		t[i] = -1
	}
	return Layer{Tiles: t, Visible: true}
}

// EnsureLayer grows the layer list to hold index i.
func (l *Level) EnsureLayer(i int) {
	for i >= len(l.Layers) {
		l.Layers = append(l.Layers, l.NewLayer())
	}
}

// GetTile returns a tile or -1.
func (l *Level) GetTile(layer, x, y int) int {
	if layer < 0 || layer >= len(l.Layers) || x < 0 || y < 0 || x >= l.Width || y >= l.Height {
		return -1
	}
	return l.Layers[layer].Tiles[y*l.Width+x]
}

// SetTile writes a tile.
func (l *Level) SetTile(layer, x, y, tile int) {
	if layer < 0 || x < 0 || y < 0 || x >= l.Width || y >= l.Height {
		return
	}
	l.EnsureLayer(layer)
	l.Layers[layer].Tiles[y*l.Width+x] = tile
}

// AddObject appends an object.
func (l *Level) AddObject(o Object) { l.Objects = append(l.Objects, o) }

// HeightAt returns the height map value in 0..8 grid coordinates, or 0.
func (l *Level) HeightAt(x, y int) float64 {
	if l.Heights == nil || x < 0 || y < 0 || x > 8 || y > 8 {
		return 0
	}
	return l.Heights[y*9+x]
}

const nwBase64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func encodeTile(idx int) string {
	if idx < 0 {
		idx = 0
	}
	ttx := idx % TilesPerRow
	tty := idx / TilesPerRow
	g := (ttx/16)*512 + (ttx % 16) + tty*16
	return string([]byte{nwBase64[(g>>6)&63], nwBase64[g&63]})
}

func decodeTile(pair string) (int, bool) {
	if len(pair) < 2 {
		return 0, false
	}
	b1 := strings.IndexByte(nwBase64, pair[0])
	b2 := strings.IndexByte(nwBase64, pair[1])
	if b1 < 0 || b2 < 0 {
		return 0, false
	}
	return NWTile((b1 << 6) + b2), true
}

// NWTile converts a tile number as stored in .nw board data to a tileset index.
func NWTile(g int) int { return (g>>4)%32*TilesPerRow + (g & 0xF) + 16*((g>>4)/32) }

// EncodeNW serialises the level in GLEVNW01 format, matching the Suite's
// saveToNW byte for byte.
func (l *Level) EncodeNW() []byte {
	var b strings.Builder
	b.WriteString("GLEVNW01\n")
	for li := 0; li < len(l.Layers); li++ {
		layer := l.Layers[li]
		if li > 0 {
			has := false
			for _, t := range layer.Tiles {
				if t >= 0 {
					has = true
					break
				}
			}
			if !has {
				continue
			}
		}
		for ty := 0; ty < l.Height; ty++ {
			if li == 0 {
				fmt.Fprintf(&b, "BOARD 0 %d %d 0 ", ty, l.Width)
				for tx := 0; tx < l.Width; tx++ {
					b.WriteString(encodeTile(layer.Tiles[ty*l.Width+tx]))
				}
				b.WriteByte('\n')
			} else {
				tx := 0
				for tx < l.Width {
					if layer.Tiles[ty*l.Width+tx] < 0 {
						tx++
						continue
					}
					rx := tx
					for rx < l.Width && layer.Tiles[ty*l.Width+rx] >= 0 {
						rx++
					}
					fmt.Fprintf(&b, "BOARD %d %d %d %d ", tx, ty, rx-tx, li)
					for x := tx; x < rx; x++ {
						b.WriteString(encodeTile(layer.Tiles[ty*l.Width+x]))
					}
					b.WriteByte('\n')
					tx = rx
				}
			}
		}
		b.WriteByte('\n')
	}
	for _, o := range l.Objects {
		switch o.Type {
		case ObjLink:
			next := o.NextLevel
			if next == "" {
				next = "-"
			}
			nx, ny := o.NextX, o.NextY
			if nx == "" {
				nx = "0"
			}
			if ny == "" {
				ny = "0"
			}
			fmt.Fprintf(&b, "LINK %s %s %s %d %d %s %s", next, num(o.X), num(o.Y), o.Width, o.Height, nx, ny)
			if o.NextLayer != 0 || o.LayerIndex != 0 {
				fmt.Fprintf(&b, " %d %d", o.NextLayer, o.LayerIndex)
			}
			b.WriteByte('\n')
		case ObjSign:
			fmt.Fprintf(&b, "SIGN %s %s", num(o.X), num(o.Y))
			if o.LayerIndex != 0 {
				fmt.Fprintf(&b, " %d", o.LayerIndex)
			}
			b.WriteByte('\n')
			b.WriteString(strings.TrimSuffix(o.Text, "\n"))
			b.WriteString("\nSIGNEND\n\n")
		case ObjChest:
			item := o.ItemName
			if item == "" {
				item = "greenrupee"
			}
			fmt.Fprintf(&b, "CHEST %s %s %s %d", num(o.X), num(o.Y), item, o.SignIndex)
			if o.LayerIndex != 0 {
				fmt.Fprintf(&b, " %d", o.LayerIndex)
			}
			b.WriteByte('\n')
		case ObjBaddy:
			fmt.Fprintf(&b, "BADDY %s %s %d", num(o.X), num(o.Y), o.BaddyType)
			if o.LayerIndex != 0 {
				fmt.Fprintf(&b, " %d", o.LayerIndex)
			}
			b.WriteByte('\n')
			for i := 0; i < 3; i++ {
				b.WriteString(o.Verses[i])
				b.WriteByte('\n')
			}
			b.WriteString("BADDYEND\n\n")
		case ObjNPC:
			img := o.Image
			if img == "" {
				img = "-"
			}
			fmt.Fprintf(&b, "NPC %s %s %s", img, num(o.X), num(o.Y))
			if o.LayerIndex != 0 {
				fmt.Fprintf(&b, " %d", o.LayerIndex)
			}
			b.WriteByte('\n')
			code := strings.TrimRight(o.Code, "\n")
			if code != "" {
				b.WriteString(code)
				b.WriteByte('\n')
			}
			b.WriteString("NPCEND\n\n")
		}
	}
	if l.TilesetName != "" {
		fmt.Fprintf(&b, "TILESET %s", l.TilesetName)
		if l.TilesetType != 0 {
			fmt.Fprintf(&b, " %d", l.TilesetType)
		}
		b.WriteByte('\n')
	}
	if l.Heights != nil {
		b.WriteString("HEIGHTS\n")
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				if col > 0 {
					b.WriteByte(',')
				}
				v := l.Heights[row*9+col]
				if math.Abs(v) < 0.0001 {
					b.WriteByte('0')
				} else {
					b.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
				}
			}
			b.WriteByte('\n')
		}
		b.WriteString("HEIGHTSEND\n")
	}
	return []byte(b.String())
}

func num(f float64) string {
	if f == math.Trunc(f) {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// DecodeNW parses a GLEVNW01 text level.
func DecodeNW(data []byte) (*Level, error) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	var lines []string
	for sc.Scan() {
		lines = append(lines, strings.TrimRight(sc.Text(), "\r"))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "GLEVNW01" {
		return nil, fmt.Errorf("not a GLEVNW01 level")
	}
	level := NewLevel()
	for i := 1; i < len(lines); i++ {
		line := lines[i]
		if line == "" {
			continue
		}
		words := strings.Split(line, " ")
		cmd := words[0]
		switch cmd {
		case "BOARD":
			if len(words) < 6 {
				continue
			}
			bx, _ := strconv.Atoi(words[1])
			by, _ := strconv.Atoi(words[2])
			bw, _ := strconv.Atoi(words[3])
			blayer, _ := strconv.Atoi(words[4])
			if blayer < 0 {
				continue
			}
			level.EnsureLayer(blayer)
			td := words[5]
			for ii := 0; ii < bw && ii*2+1 < len(td); ii++ {
				pair := td[ii*2 : ii*2+2]
				if pair == "//" && blayer > 0 {
					continue
				}
				idx, ok := decodeTile(pair)
				if !ok {
					continue
				}
				level.SetTile(blayer, bx+ii, by, idx)
			}
		case "TILESET":
			if len(words) >= 2 {
				level.TilesetName = words[1]
				level.TilesetType = 0
				if len(words) >= 3 {
					level.TilesetType, _ = strconv.Atoi(words[2])
				}
			}
		case "CHEST":
			if len(words) >= 5 {
				x := atoi(words[1])
				y := atoi(words[2])
				o := Object{X: float64(x), Y: float64(y), Type: ObjChest, ItemName: words[3], SignIndex: atoi(words[4])}
				if len(words) > 5 {
					o.LayerIndex = atoi(words[5])
				}
				level.AddObject(o)
			}
		case "BADDY":
			if len(words) >= 4 {
				o := Object{X: float64(atoi(words[1])), Y: float64(atoi(words[2])), Type: ObjBaddy, BaddyType: atoi(words[3])}
				if len(words) > 4 {
					o.LayerIndex = atoi(words[4])
				}
				var verses []string
				for i++; i < len(lines) && lines[i] != "BADDYEND"; i++ {
					verses = append(verses, lines[i])
				}
				for j := 0; j < 3 && j < len(verses); j++ {
					o.Verses[j] = verses[j]
				}
				level.AddObject(o)
			}
		case "SIGN":
			if len(words) >= 3 {
				o := Object{X: float64(atoi(words[1])), Y: float64(atoi(words[2])), Type: ObjSign}
				if len(words) > 3 {
					o.LayerIndex = atoi(words[3])
				}
				var text strings.Builder
				for i++; i < len(lines) && lines[i] != "SIGNEND"; i++ {
					text.WriteString(lines[i])
					text.WriteByte('\n')
				}
				o.Text = text.String()
				level.AddObject(o)
			}
		case "LINK":
			if len(words) >= 8 {
				lni := 1
				for lni < len(words) && !isNumber(words[lni]) {
					lni++
				}
				if lni+3 >= len(words) {
					continue
				}
				next := strings.Join(words[1:lni], " ")
				if next == "-" {
					next = ""
				}
				o := Object{
					Type: ObjLink, NextLevel: next,
					X: parseFloat(words[lni]), Y: parseFloat(words[lni+1]),
					Width: atoi(words[lni+2]), Height: atoi(words[lni+3]),
				}
				if lni+4 < len(words) {
					o.NextX = words[lni+4]
				}
				if lni+5 < len(words) {
					o.NextY = words[lni+5]
				}
				if lni+6 < len(words) {
					o.NextLayer = atoi(words[lni+6])
				}
				if lni+7 < len(words) {
					o.LayerIndex = atoi(words[lni+7])
				}
				level.AddObject(o)
			}
		case "NPC":
			if len(words) >= 4 {
				o := Object{Type: ObjNPC, Image: words[1], X: parseFloat(words[2]), Y: parseFloat(words[3])}
				if o.Image == "-" {
					o.Image = ""
				}
				if len(words) > 4 {
					o.LayerIndex = atoi(words[4])
				}
				var code strings.Builder
				for i++; i < len(lines) && lines[i] != "NPCEND"; i++ {
					code.WriteString(lines[i])
					code.WriteByte('\n')
				}
				o.Code = strings.TrimRight(code.String(), "\n")
				level.AddObject(o)
			}
		case "HEIGHTS":
			h := [81]float64{}
			row := 0
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "HEIGHTSEND" && row < 9; i++ {
				vals := splitValues(lines[i])
				for col := 0; col < 9 && col < len(vals); col++ {
					h[row*9+col] = parseFloat(vals[col])
				}
				row++
			}
			level.Heights = &h
		}
	}
	return level, nil
}

func splitValues(s string) []string {
	return strings.Fields(strings.ReplaceAll(s, ",", " "))
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func atoi(s string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(s))
	return v
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

// Decode parses either NW text or a legacy binary Graal level.
func Decode(data []byte, name string) (*Level, error) {
	trimmed := bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte("GLEVNW01")) {
		return DecodeNW(data)
	}
	if len(data) >= 8 && (bytes.HasPrefix(data, []byte("GR")) || bytes.HasPrefix(data, []byte("Z3"))) {
		return DecodeLegacy(data)
	}
	return nil, fmt.Errorf("%s: unknown level format", name)
}

// Encode serialises back to the level's source format. NW is lossless; legacy
// binary output is produced by EncodeGraal.
func (l *Level) Encode() []byte {
	if l.SourceFormat == "graal" || l.SourceFormat == "zelda" {
		return l.EncodeLegacy(l.SourceFormat == "zelda")
	}
	return l.EncodeNW()
}

// EncodeGraal writes the legacy binary level format. It mirrors saveToGraal in
// leveleditor.js, including its control-code run compression.
func (l *Level) EncodeLegacy(isZelda bool) []byte {
	header := "GR-V1.03"
	if isZelda {
		header = "Z3-V1.04"
	} else if l.Heights != nil {
		header = "GR-V1.04"
	}
	bits := 13
	if isZelda {
		bits = 12
	}
	var out []byte
	out = append(out, []byte(header)...)
	out = append(out, 0)
	type bitWriter struct {
		buf  uint32
		n    uint
		data []byte
	}
	var bw bitWriter
	bw.data = out
	write := func(v uint32) {
		bw.buf |= v << bw.n
		bw.n += uint(bits)
		for bw.n >= 8 {
			bw.data = append(bw.data, byte(bw.buf))
			bw.buf >>= 8
			bw.n -= 8
		}
	}
	conv := func(tile int) uint32 {
		if tile < 0 {
			tile = 0
		}
		ttx := tile % TilesPerRow
		tty := tile / TilesPerRow
		g := (ttx/16)*512 + (ttx % 16) + tty*16
		return uint32(g)
	}
	tiles := l.Layers[0].Tiles
	for i := 0; i < 4096; i++ {
		v := uint32(0)
		if i < len(tiles) && tiles[i] >= 0 {
			v = conv(tiles[i])
		}
		write(v)
	}
	if bw.n > 0 {
		bw.data = append(bw.data, byte(bw.buf))
		bw.buf = 0
		bw.n = 0
	}
	out = bw.data
	line := func(s string) { out = append(out, []byte(s)...); out = append(out, '\n') }
	line("#")
	line("#")
	for _, o := range l.Objects {
		switch o.Type {
		case ObjLink:
			next := o.NextLevel
			if next == "" {
				next = "-"
			}
			line(fmt.Sprintf("%s %s %s %d %d %s %s", next, num(o.X), num(o.Y), o.Width, o.Height, def(o.NextX, "0"), def(o.NextY, "0")))
		}
	}
	// Baddies use signed bytes terminated by a (-1,-1,-1) record.
	for _, o := range l.Objects {
		if o.Type != ObjBaddy {
			continue
		}
		out = append(out, byte(int8(int(o.X))), byte(int8(int(o.Y))), byte(int8(o.BaddyType)))
		line(strings.Join(o.Verses[:], "\\"))
	}
	out = append(out, 0xff, 0xff, 0xff)
	line("")
	// NPCs are encoded as (x+32, y+32, image '#' code with newlines as 0xA7).
	if !isZelda {
		for _, o := range l.Objects {
			if o.Type != ObjNPC {
				continue
			}
			out = append(out, byte(int(o.X)+32), byte(int(o.Y)+32))
			out = append(out, []byte(o.Image)...)
			if o.Code != "" {
				out = append(out, '#')
				out = append(out, []byte(strings.ReplaceAll(o.Code, "\n", "\xa7"))...)
			}
			out = append(out, '\n')
		}
	}
	if !isZelda {
		for _, o := range l.Objects {
			if o.Type != ObjChest {
				continue
			}
			idx := chestIndex(o.ItemName)
			out = append(out, byte(int(o.X)+32), byte(int(o.Y)+32), byte(idx+32), byte(o.SignIndex+32), '\n')
		}
	}
	// Signs use the Graal sign font encoding. Plain text is preserved using
	// the same 5-bit alphabet the editor decodes.
	for _, o := range l.Objects {
		if o.Type != ObjSign {
			continue
		}
		out = append(out, byte(int(o.X)+32), byte(int(o.Y)+32))
		out = append(out, []byte(EncodeSignText(o.Text))...)
		out = append(out, '\n')
	}
	line("HEIGHTS")
	for row := 0; row < 9; row++ {
		var vals []string
		for col := 0; col < 9; col++ {
			v := 0.0
			if l.Heights != nil {
				v = l.Heights[row*9+col]
			}
			vals = append(vals, num(v))
		}
		line(strings.Join(vals, ","))
	}
	line("HEIGHTSEND")
	return out
}

func def(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// ChestItems is the legacy chest item table.
var ChestItems = []string{"greenrupee", "bluerupee", "redrupee", "bombs", "darts", "heart", "glove1", "bow", "bomb", "shield", "sword", "fullheart", "superbomb", "battleaxe", "goldenrupee", "mirrorshield", "glove2", "bow2", "lamp", "hammer", "magicwand"}

func chestIndex(name string) int {
	for i, v := range ChestItems {
		if v == name {
			return i
		}
	}
	return 0
}

// DecodeGraal parses a legacy binary Graal or Zelda level.
func DecodeLegacy(data []byte) (*Level, error) {
	if len(data) < 9 {
		return nil, fmt.Errorf("level too short")
	}
	header := string(data[:8])
	isZelda := strings.HasPrefix(header, "Z3")
	isGraal := strings.HasPrefix(header, "GR")
	if !isZelda && !isGraal {
		return nil, fmt.Errorf("unknown legacy level header %q", header)
	}
	bits := 12
	if header == "GR-V1.02" || header == "GR-V1.03" || header == "GR-V1.04" {
		bits = 13
	}
	controlBit := uint32(0x800)
	if bits == 13 {
		controlBit = 0x1000
	}
	hasNPCs := isGraal
	hasChests := header == "GR-V1.02" || header == "GR-V1.03" || header == "GR-V1.04"
	level := NewLevel()
	level.SourceFormat = "graal"
	if isZelda {
		level.SourceFormat = "zelda"
	}
	cvt := func(g int) int {
		tx := (g & 0xF) + 16*((g>>4)/32)
		return ((g>>4)%32)*TilesPerRow + tx
	}
	pos := 8
	var buf uint32
	var read uint
	count := 1
	haveTileA := false
	var tileA int
	doubleMode := false
	board := make([]int, 0, 4096)
	for len(board) < 4096 && pos < len(data) {
		for read < uint(bits) && pos < len(data) {
			buf += uint32(data[pos]) << read
			pos++
			read += 8
		}
		if read < uint(bits) {
			break
		}
		code := int(buf & ((1 << bits) - 1))
		buf >>= uint(bits)
		read -= uint(bits)
		if uint32(code)&controlBit != 0 {
			if code&0x100 != 0 {
				doubleMode = true
			}
			count = code & 0xFF
			continue
		}
		switch {
		case count == 1:
			board = append(board, cvt(code))
		case doubleMode:
			if !haveTileA {
				tileA = code
				haveTileA = true
				continue
			}
			for i := 0; i < count && len(board) < 4095; i++ {
				board = append(board, cvt(tileA), cvt(code))
			}
			haveTileA = false
			doubleMode = false
			count = 1
		default:
			for i := 0; i < count && len(board) < 4096; i++ {
				board = append(board, cvt(code))
			}
			count = 1
		}
	}
	for i := 0; i < 4096; i++ {
		if i < len(board) {
			level.Layers[0].Tiles[i] = board[i]
		} else {
			level.Layers[0].Tiles[i] = 0
		}
	}
	readLine := func() string {
		start := pos
		for pos < len(data) && data[pos] != '\n' {
			pos++
		}
		s := string(data[start:pos])
		if pos < len(data) {
			pos++
		}
		return strings.TrimSuffix(s, "\r")
	}
	for pos < len(data) {
		line := readLine()
		if strings.TrimSpace(line) == "#" {
			break
		}
		p := strings.Split(line, " ")
		if len(p) >= 7 {
			lni := 0
			for lni < len(p) && !isNumber(p[lni]) {
				lni++
			}
			if lni+3 < len(p) {
				next := strings.Join(p[:lni], " ")
				if next == "-" {
					next = ""
				}
				o := Object{Type: ObjLink, NextLevel: next, X: parseFloat(p[lni]), Y: parseFloat(p[lni+1]), Width: atoi(p[lni+2]), Height: atoi(p[lni+3])}
				if lni+4 < len(p) {
					o.NextX = p[lni+4]
				}
				if lni+5 < len(p) {
					o.NextY = p[lni+5]
				}
				level.AddObject(o)
			}
		}
	}
	for pos+2 < len(data) {
		x := int(int8(data[pos]))
		y := int(int8(data[pos+1]))
		t := int(int8(data[pos+2]))
		pos += 3
		vl := readLine()
		if x == -1 && y == -1 && t == -1 {
			break
		}
		v := strings.Split(vl, "\\")
		o := Object{Type: ObjBaddy, X: float64(x), Y: float64(y), BaddyType: t}
		for i := 0; i < 3 && i < len(v); i++ {
			o.Verses[i] = v[i]
		}
		level.AddObject(o)
	}
	if hasNPCs {
		for pos < len(data) {
			line := readLine()
			if line == "" || strings.TrimSpace(line) == "#" {
				break
			}
			if len(line) < 2 {
				continue
			}
			nx := float64(line[0] - 32)
			ny := float64(line[1] - 32)
			hi := strings.IndexByte(line[2:], '#')
			var image, code string
			if hi >= 0 {
				image = line[2 : 2+hi]
				code = strings.ReplaceAll(line[3+hi:], "\xa7", "\n")
			} else {
				image = line[2:]
			}
			level.AddObject(Object{Type: ObjNPC, X: nx, Y: ny, Image: image, Code: code})
		}
	}
	if hasChests {
		for pos < len(data) {
			line := readLine()
			if line == "" || strings.TrimSpace(line) == "#" {
				break
			}
			if len(line) < 4 {
				continue
			}
			idx := int(line[2] - 32)
			item := "greenrupee"
			if idx >= 0 && idx < len(ChestItems) {
				item = ChestItems[idx]
			}
			level.AddObject(Object{Type: ObjChest, X: float64(line[0] - 32), Y: float64(line[1] - 32), ItemName: item, SignIndex: int(line[3] - 32)})
		}
	}
	for pos < len(data) {
		line := readLine()
		if strings.TrimSpace(line) == "HEIGHTS" {
			h := [81]float64{}
			row := 0
			for pos < len(data) && row < 9 {
				vals := splitValues(readLine())
				if len(vals) > 0 && vals[0] == "HEIGHTSEND" {
					break
				}
				for col := 0; col < 9 && col < len(vals); col++ {
					h[row*9+col] = parseFloat(vals[col])
				}
				row++
			}
			level.Heights = &h
			break
		}
		if len(line) < 2 {
			continue
		}
		level.AddObject(Object{Type: ObjSign, X: float64(line[0] - 32), Y: float64(line[1] - 32), Text: DecodeSignText(line[2:])})
	}
	return level, nil
}

// SignGlyphs is the Graal sign font alphabet used by the suite.
const SignGlyphs = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!?-.,#>()#####\"####':/~&### <####;\n"

// SignSymbols names the symbols a sign writes as '#' and one of these letters.
const SignSymbols = "ABXYudlrhxyz4."

// SignHashGlyph is the glyph of a '#' that names no symbol.
const SignHashGlyph = 86

// SignSymbolGlyphs is the run of glyphs of each of SignSymbols.
var SignSymbolGlyphs = [][]int{{91}, {92}, {93}, {94}, {77}, {78}, {79}, {80}, {74, 75}, {71}, {72}, {73}, {87, 88}, {67}}

// SignWidths is the per-glyph pixel width table.
var SignWidths = []int{6, 6, 6, 6, 6, 6, 6, 6, 3, 6, 6, 6, 7, 6, 6, 6, 6, 6, 6, 7, 6, 7, 7, 7, 7, 6, 6, 6, 6, 6, 6, 6, 6, 6, 3, 5, 6, 3, 7, 6, 6, 6, 6, 5, 6, 6, 6, 7, 7, 7, 7, 6, 6, 4, 6, 6, 6, 6, 6, 6, 6, 6, 3, 7, 6, 4, 4, 6, 6, 6, 6, 6, 6, 6, 8, 8, 5, 7, 7, 7, 7, 4, 3, 7, 8, 7, 8, 8, 8, 4, 6, 8, 8, 8, 8, 6, 2, 0, 0, 0}

// DecodeSignText decodes the sign alphabet to plain text.
func DecodeSignText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		idx := int(s[i]) - 32
		if idx < 0 || idx >= len(SignGlyphs) {
			continue
		}
		b.WriteByte(SignGlyphs[idx])
		if SignGlyphs[idx] != '#' {
			continue
		}
		if symbol := slices.IndexFunc(SignSymbolGlyphs, func(run []int) bool { return run[0] == idx }); symbol >= 0 {
			b.WriteByte(SignSymbols[symbol])
			i += len(SignSymbolGlyphs[symbol]) - 1
		}
	}
	return b.String()
}

// EncodeSignText encodes text using the sign alphabet.
func EncodeSignText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '#' {
			if i+1 < len(s) && strings.IndexByte(SignSymbols, s[i+1]) >= 0 {
				for _, glyph := range SignSymbolGlyphs[strings.IndexByte(SignSymbols, s[i+1])] {
					b.WriteByte(byte(glyph + 32))
				}
				i++
			} else {
				b.WriteByte(SignHashGlyph + 32)
			}
		} else if idx := strings.IndexByte(SignGlyphs, s[i]); idx >= 0 {
			b.WriteByte(byte(idx + 32))
		}
	}
	return b.String()
}
