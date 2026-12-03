package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const lgSkip = 0xffff

type lgRGB struct{ R, G, B int }

type lgPattern struct {
	W int
	T []int
}

func lgP(w int, t ...int) lgPattern { return lgPattern{W: w, T: t} }

func lgAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func lgNear(c lgRGB, r, g, b int) bool {
	return lgAbs(c.R-r)+lgAbs(c.G-g)+lgAbs(c.B-b) < 32
}

func lgLevelName(col, row, cols, rows int) string {
	letters := string(rune('a' + col%26))
	if cols > 26 {
		letters = string(rune('a'+col/26%26)) + letters
	}
	pad := 1
	if rows > 99 {
		pad = 3
	} else if rows > 9 {
		pad = 2
	}
	return letters + fmt.Sprintf("%0*d", pad, row+1)
}

func lgLevelStem(prefix, name string) string {
	if strings.HasSuffix(prefix, "_") || strings.HasSuffix(prefix, "-") {
		return prefix + name
	}
	return prefix + "_" + name
}

const lgAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func lgLevelText(tiles []int, links []string) string {
	var b strings.Builder
	b.WriteString("GLEVNW01\n")
	for y := 0; y < 64; y++ {
		fmt.Fprintf(&b, "BOARD 0 %d 64 0 ", y)
		for x := 0; x < 64; x++ {
			tile := 0x7ff
			if i := y*64 + x; i < len(tiles) {
				tile = tiles[i]
			}
			b.WriteByte(lgAlphabet[(tile>>6)&63])
			b.WriteByte(lgAlphabet[tile&63])
		}
		b.WriteByte('\n')
	}
	for _, link := range links {
		b.WriteString(link)
		b.WriteByte('\n')
	}
	return b.String()
}

func levelGenGmapName(prefix string) string {
	var b strings.Builder
	for _, r := range prefix {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "world"
	}
	return b.String()
}

func paintLevelGenWorld(g *levelGenTool) [][]int {
	w, h, world := g.W, g.H, paintLevelGenTiles(g)
	cols, rows := w/64, h/64
	levels := make([][]int, cols*rows)
	for i := range levels {
		levels[i] = make([]int, 4096)
		for j := range levels[i] {
			levels[i][j] = 0x7ff
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			levels[(y/64)*cols+x/64][(y%64)*64+x%64] = world[y*w+x]
		}
	}
	return levels
}

func paintLevelGenTiles(g *levelGenTool) []int {
	w, h := g.W, g.H
	source := append([]lgRGB(nil), g.Grid...)
	working := append([]lgRGB(nil), source...)
	world := make([]int, w*h)
	for i := range world {
		world[i] = 0x7ff
	}
	grass := lgRGB{24, 140, 24}
	mountain := lgRGB{128, 0, 0}
	water := lgRGB{0, 0, 255}
	trees := lgRGB{181, 239, 189}
	sandOverlay := lgRGB{196, 0, 0}
	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h }
	src := func(x, y int) lgRGB { return source[y*w+x] }
	get := func(x, y int) int {
		if !in(x, y) {
			return lgSkip
		}
		return world[y*w+x]
	}
	set := func(x, y, tile int) {
		if in(x, y) && tile != lgSkip {
			world[y*w+x] = tile
		}
	}
	blit := func(p lgPattern, x, y int) {
		for i, t := range p.T {
			set(x+i%p.W, y+i/p.W, t)
		}
	}
	stampGrass := func(p lgPattern, x, y int) bool {
		for i, t := range p.T {
			if t == lgSkip || get(x+i%p.W, y+i/p.W) != 0x7ff {
				return false
			}
		}
		blit(p, x, y)
		return true
	}
	buildMask := func(target lgRGB, cliffPass bool) [][]bool {
		mw, mh := (w+5)/6, (h+5)/6
		mask := make([][]bool, mh)
		for y := range mask {
			mask[y] = make([]bool, mw)
		}
		valid := func(c lgRGB) bool {
			return lgNear(c, grass.R, grass.G, grass.B) || lgNear(c, target.R, target.G, target.B) || cliffPass && lgNear(c, 0, 106, 0)
		}
		ism := func(c lgRGB) bool { return lgNear(c, target.R, target.G, target.B) }
		for x := 0; x < mw; x++ {
			for y := 0; y < mh; y++ {
				x0, x1 := min(x*6+2, w-1), min(x*6+7, w-1)
				y0, y1 := y*6, min(y*6+5, h-1)
				a, b, c, d := working[y0*w+x0], working[y0*w+x1], working[y1*w+x0], working[y1*w+x1]
				mask[y][x] = (ism(a) || ism(b) || ism(c) || ism(d)) && valid(a) && valid(b) && valid(c) && valid(d)
				if mask[y][x] {
					fill := a
					if !ism(a) && !ism(b) && ism(c) {
						fill = c
					}
					sx, ex := x*6, min(x*6+5, w-1)
					if cliffPass {
						sx, ex = x0, x1
					}
					for py := y * 6; py <= y1; py++ {
						for px := sx; px <= ex; px++ {
							working[py*w+px] = fill
						}
					}
				}
			}
		}
		return mask
	}
	edge := func(mask [][]bool, patterns []lgPattern) {
		at := func(x, y int) bool { return y >= 0 && y < len(mask) && x >= 0 && x < len(mask[0]) && mask[y][x] }
		mw, mh := len(mask[0]), len(mask)
		for x := 0; x < mw; x++ {
			for y := 0; y < mh; y++ {
				if !at(x, y) {
					continue
				}
				l, r := x > 0 && !at(x-1, y), x+1 < mw && !at(x+1, y)
				nw, n, ne := x > 0 && y > 0 && !at(x-1, y-1), y > 0 && !at(x, y-1), x+1 < mw && y > 0 && !at(x+1, y-1)
				sw, s, se := x > 0 && y+1 < mh && !at(x-1, y+1), y+1 < mh && !at(x, y+1), x+1 < mw && y+1 < mh && !at(x+1, y+1)
				if nw && ne {
					n = true
				}
				if nw && sw {
					l = true
				}
				if sw && se {
					s = true
				}
				if ne && se {
					r = true
				}
				c := 0
				for _, v := range []bool{l, n, s, r} {
					if v {
						c++
					}
				}
				put := func(i int) { blit(patterns[i], x*6, y*6) }
				if s && n || r && l || l && n && se || l && s && ne || r && s && nw || r && n && sw {
					put(0)
				} else if c == 2 {
					switch {
					case l && n:
						put(5)
					case l && s:
						put(6)
					case s && r:
						put(7)
					default:
						put(8)
					}
				} else if c == 1 {
					switch {
					case se && n || r && nw:
						put(8)
					case sw && n || ne && l:
						put(5)
					case nw && s || se && l:
						put(6)
					case ne && s || r && sw:
						put(7)
					case n:
						put(1)
					case l:
						put(2)
					case s:
						put(3)
					default:
						put(4)
					}
				} else {
					d := 0
					for _, v := range []bool{nw, ne, sw, se} {
						if v {
							d++
						}
					}
					if d == 2 {
						if nw && se {
							put(13)
						} else if ne && sw {
							put(14)
						}
					} else if d == 1 {
						switch {
						case nw:
							put(9)
						case sw:
							put(10)
						case se:
							put(11)
						default:
							put(12)
						}
					} else {
						put(15)
					}
				}
			}
		}
	}
	renderDetail := func(matches func(lgRGB) bool, patterns []int, interior func(c lgRGB, x, y, a, b int, hasAB bool) int) {
		missing := func(x, y int) bool { return in(x, y) && !matches(src(x, y)) }
		for x := 0; x < w; x++ {
			for y := 0; y < h; y++ {
				c := src(x, y)
				if !matches(c) {
					continue
				}
				stamp := func(i int) { set(x-2, y, patterns[i]) }
				l, r := missing(x-1, y), missing(x+1, y)
				nw, n, ne := missing(x-1, y-1), missing(x, y-1), missing(x+1, y-1)
				sw, s, se := missing(x-1, y+1), missing(x, y+1), missing(x+1, y+1)
				if nw && ne {
					n = true
				}
				if nw && sw {
					l = true
				}
				if sw && se {
					s = true
				}
				if ne && se {
					r = true
				}
				count := 0
				for _, v := range []bool{l, n, s, r} {
					if v {
						count++
					}
				}
				if n && s || l && r || l && n && se || l && s && ne || r && s && nw || r && n && sw {
					stamp(0)
				} else if count == 2 {
					switch {
					case l && n:
						stamp(1)
					case l && s:
						stamp(2)
					case s && r:
						stamp(3)
					default:
						stamp(4)
					}
				} else if count == 1 {
					switch {
					case n && se || r && nw:
						stamp(4)
					case n && sw || l && ne:
						stamp(1)
					case s && nw || l && se:
						stamp(2)
					case s && ne || r && sw:
						stamp(3)
					case n:
						stamp(interior(c, x, y, 5, 6, true))
					case l:
						stamp(7)
					case s:
						stamp(interior(c, x, y, 8, 9, true))
					default:
						stamp(10)
					}
				} else {
					diagonal := 0
					for _, v := range []bool{nw, ne, sw, se} {
						if v {
							diagonal++
						}
					}
					if diagonal == 2 {
						if nw && se {
							stamp(15)
						} else if ne && sw {
							stamp(16)
						}
					} else if diagonal == 1 {
						switch {
						case nw:
							stamp(11)
						case sw:
							stamp(12)
						case se:
							stamp(13)
						default:
							stamp(14)
						}
					} else {
						stamp(interior(c, x, y, 0, 0, false))
					}
				}
			}
		}
	}
	overlay := func(target lgRGB) [][]bool {
		mw, mh := (w+5)/6, (h+5)/6
		mask := make([][]bool, mh)
		for y := range mask {
			mask[y] = make([]bool, mw)
		}
		for x := 0; x < mw; x++ {
			for y := 0; y < mh; y++ {
				half := 0
				if y&1 != 0 {
					half = -1
				}
				bx, by := x*6-1+half*3, y*6
				cx, cy := bx+6, by+2
				if cx < 0 || cx >= w || cy < 0 || cy >= h || !lgNear(working[cy*w+cx], target.R, target.G, target.B) {
					continue
				}
				foreign := false
				for py := 0; py < 10 && !foreign; py++ {
					for px := 0; px < 8; px++ {
						sx, sy := bx+px+2, by+py
						if sx < 0 || sx >= w || sy < 0 || sy >= h {
							continue
						}
						c := working[sy*w+sx]
						if !lgNear(c, grass.R, grass.G, grass.B) && !lgNear(c, target.R, target.G, target.B) {
							foreign = true
							break
						}
					}
				}
				mask[y][x] = !foreign
			}
		}
		return mask
	}
	mountainEdges := lgMountainEdges()
	waterEdges := lgWaterEdges()
	edge(buildMask(mountain, true), mountainEdges)
	sand := []int{lgSkip, 0x176, 0x188, 0x169, 0x177, 0x166, 0x167, 0x1a7, 0x178, 0x179, 0x197, 0x186, 0x189, 0x168, 0x187, 0xfe9, 0xff9, 0xf, 0x8, 0x12d, 0xaa, 0xab, 0x12d}
	puddle := []int{lgSkip, 0x176, 0x188, 0x169, 0x177, 0x1c4, 0x1c5, 0x1d4, 0x1f6, 0x1f7, 0x1bb, 0x1c6, 0x196, 0x1b7, 0x1e7, 0xfe9, 0xff9, 0x1f4, 0x18e}
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			if lgNear(src(x, y), 255, 0, 0) {
				set(x-2, y, 0x10)
			}
		}
	}
	renderDetail(func(c lgRGB) bool {
		return lgNear(c, 150, 110, 0) || lgNear(c, 113, 82, 0) || lgNear(c, 83, 61, 0)
	}, sand, func(c lgRGB, x, y, a, b int, hasAB bool) int {
		if hasAB {
			if x&1 != 0 {
				return b
			}
			return a
		}
		if lgNear(c, 150, 110, 0) {
			return 19 + x&1 + (y&1)<<1
		}
		if lgNear(c, 113, 82, 0) {
			return 18
		}
		return 17
	})
	renderDetail(func(c lgRGB) bool {
		return lgNear(c, 0, 255, 255) || lgNear(c, 0, 179, 179)
	}, puddle, func(c lgRGB, x, y, a, b int, hasAB bool) int {
		if hasAB {
			if x&1 != 0 {
				return b
			}
			return a
		}
		if lgNear(c, 0, 255, 255) {
			return 18
		}
		return 17
	})
	for x := 0; x+1 < w; x += 2 {
		for y := 0; y+1 < h; y += 2 {
			c := src(x, y)
			var typ [3]int
			var tiles [4]int
			switch {
			case lgNear(c, 0, 106, 0):
				typ, tiles = [3]int{0, 106, 0}, [4]int{0x1a4, 0x1a5, 0x1b4, 0x1b5}
			case lgNear(c, 0, 66, 0):
				typ, tiles = [3]int{0, 66, 0}, [4]int{0x2, 0x3, 0x12, 0x13}
			default:
				continue
			}
			valid := true
			for py := 0; py < 2; py++ {
				for px := 0; px < 2; px++ {
					q := src(x+px, y+py)
					if !lgNear(q, grass.R, grass.G, grass.B) && !lgNear(q, typ[0], typ[1], typ[2]) {
						valid = false
					}
				}
			}
			if valid {
				stampGrass(lgP(2, tiles[:]...), x-2, y)
			}
		}
	}
	edge(buildMask(water, false), waterEdges)
	renderOverlay := func(mask [][]bool, s lgOverlayPatterns) {
		at := func(x, y int) bool { return y >= 0 && y < len(mask) && x >= 0 && x < len(mask[0]) && mask[y][x] }
		for x := 0; x < len(mask[0]); x++ {
			for y := 0; y < len(mask); y++ {
				if !at(x, y) {
					continue
				}
				half := 0
				if y&1 != 0 {
					half = -1
				}
				left, right := at(x-1, y), at(x+1, y)
				ul, ur := at(x+half, y-1), at(x+half+1, y-1)
				dl, dr := at(x+half, y+1), at(x+half+1, y+1)
				bx, by := x*6-1+half*3, y*6
				blit(s.base, bx+1, by+1)
				if ur {
					blit(s.urJoined, bx+4, by)
				} else {
					blit(s.urOpen, bx+4, by)
				}
				if ur && !right {
					blit(s.urCorner, bx+7, by+1)
				}
				if !ur && !right {
					blit(s.urGap, bx+7, by+1)
				}
				if !right {
					blit(s.rightEdge, bx+7, by+3)
					if !dr {
						blit(s.rightCorner, bx+7, by+6)
					}
				}
				if !dr {
					blit(s.rightWall, bx+5, by+6)
				}
				if dl && !dr {
					blit(s.rightJoin, bx+4, by+6)
				}
				if ul {
					blit(s.ulJoined, bx+1, by)
				} else {
					blit(s.ulOpen, bx+1, by)
				}
				if ul && !left {
					blit(s.ulCorner, bx, by+1)
				}
				if !ul && !left {
					blit(s.ulGap, bx, by+1)
				}
				if !left {
					blit(s.leftEdge, bx, by+3)
					if !dl {
						blit(s.leftCorner, bx, by+6)
					}
				}
				if !dl {
					blit(s.leftWall, bx+1, by+6)
				}
				if !dl && dr {
					blit(s.leftJoin, bx+3, by+6)
				}
				if !dl && !dr {
					blit(s.centerWall, bx+3, by+6)
				}
			}
		}
	}
	renderOverlay(overlay(trees), lgTreePatterns())
	renderOverlay(overlay(sandOverlay), lgSandPatterns())
	return world
}

type lgOverlayPatterns struct {
	base, urJoined, urOpen, urCorner, urGap, rightEdge, rightCorner, rightWall, rightJoin   lgPattern
	ulJoined, ulOpen, ulCorner, ulGap, leftEdge, leftCorner, leftWall, leftJoin, centerWall lgPattern
}

func lgTreePatterns() lgOverlayPatterns {
	return lgOverlayPatterns{
		base:        lgP(6, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x29, 0x2a, 0x2b, 0x2c, 0x2d, 0x2e, 0x39, 0x3a, 0x3b, 0x3c, 0x3d, 0x3e, 0x49, 0x4a, 0x4b, 0x4c, 0x4d, 0x4e, 0x59, 0x5a, 0x5b, 0x5c, 0x5d, 0x5e),
		urJoined:    lgP(3, 0x0c, 0xc2, 0xc3),
		urOpen:      lgP(3, 0x0c, 0x0d, 0x0e),
		urCorner:    lgP(1, 0xd1, 0xe1),
		urGap:       lgP(1, 0x1f, 0x2f),
		rightEdge:   lgP(1, 0x3f, 0x4f, 0x5f),
		rightCorner: lgP(1, 0x6f, 0x7f),
		rightWall:   lgP(2, 0x6d, 0x6e, 0x7d, 0x7e, 0x8d, 0x8e, 0x9d, lgSkip),
		rightJoin:   lgP(1, 0x6c),
		ulJoined:    lgP(3, 0xc0, 0xc1, 0x0b),
		ulOpen:      lgP(3, 0x09, 0x0a, 0x0b),
		ulCorner:    lgP(1, 0xd0, 0xe0),
		ulGap:       lgP(1, 0x18, 0x28),
		leftEdge:    lgP(1, 0x38, 0x48, 0x58),
		leftCorner:  lgP(1, 0x68, 0x78),
		leftWall:    lgP(2, 0x69, 0x6a, 0x79, 0x7a, 0x89, 0x8a, lgSkip, 0x9a),
		leftJoin:    lgP(1, 0x6b),
		centerWall:  lgP(2, 0x6b, 0x6c, 0x7b, 0x7c, 0x8b, 0x8c, 0x9b, 0x9c),
	}
}

func lgSandPatterns() lgOverlayPatterns {
	return lgOverlayPatterns{
		base:        lgP(6, 0x491, 0x492, 0x493, 0x494, 0x495, 0x496, 0x4a1, 0x4a2, 0x4a3, 0x4a4, 0x4a5, 0x4a6, 0x4b1, 0x4b2, 0x4b3, 0x4b4, 0x4b5, 0x4b6, 0x4c1, 0x4c2, 0x4c3, 0x4c4, 0x4c5, 0x4c6, 0x4d1, 0x4d2, 0x4d3, 0x4d4, 0x4d5, 0x4d6),
		urJoined:    lgP(3, 0x484, 0xe0e, 0xe0f),
		urOpen:      lgP(3, 0x484, 0x485, 0x486),
		urCorner:    lgP(1, 0xe1f, 0xe2f),
		urGap:       lgP(1, 0x497, 0x4a7),
		rightEdge:   lgP(1, 0x4b7, 0x4c7, 0x4d7),
		rightCorner: lgP(1, 0x6f, 0x7f),
		rightWall:   lgP(2, 0x4e5, 0x4e6, 0x7d, 0x7e, 0x8d, 0x8e, 0x9d, lgSkip),
		rightJoin:   lgP(1, 0x4e4),
		ulJoined:    lgP(3, 0xe0c, 0xe0d, 0x483),
		ulOpen:      lgP(3, 0x481, 0x482, 0x483),
		ulCorner:    lgP(1, 0xe1e, 0xe2e),
		ulGap:       lgP(1, 0x490, 0x4a0),
		leftEdge:    lgP(1, 0x4b0, 0x4c0, 0x4d0),
		leftCorner:  lgP(1, 0x68, 0x78),
		leftWall:    lgP(2, 0x4e1, 0x4e2, 0x79, 0x7a, 0x89, 0x8a, lgSkip, 0x9a),
		leftJoin:    lgP(1, 0x4e3),
		centerWall:  lgP(2, 0x4e3, 0x4e4, 0x5b5, 0x5b6, 0x8b, 0x8c, 0x9b, 0x9c),
	}
}

func lgMountainEdges() []lgPattern {
	m := make([]lgPattern, 16)
	m[0] = lgP(1, lgSkip)
	m[1] = lgP(6, 0x9e, 0x9f, 0x9e, 0x9f, 0x9e, 0x9f, 0x8f, 0x8f, 0x8f, 0x8f, 0x8f, 0x8f, 0xaf, 0xae, 0xaf, 0xae, 0xaf, 0xae, 0x12e, 0x12f, 0x12e, 0x12f, 0x12e, 0x12f, 0xbf, 0xbe, 0xbf, 0xbe, 0xbf, 0xbe, 0xa8, 0xa8, 0xa8, 0xa8, 0xa8, 0xa8)
	m[2] = lgP(6, 0xac0, 0x8f, 0xd2, 0xd3, 0xd4, 0xd5, 0xac0, 0x8f, 0xe2, 0xe3, 0xe4, 0xd5, 0xac0, 0x8f, 0xd2, 0xd3, 0xd4, 0xd5, 0xac0, 0x8f, 0xe2, 0xe3, 0xe4, 0xd5, 0xac0, 0x8f, 0xd2, 0xd3, 0xd4, 0xd5, 0xac0, 0x8f, 0xe2, 0xe3, 0xe4, 0xd5)
	m[3] = lgP(6, 0xa9, 0xa9, 0xa9, 0xa9, 0xa9, 0xa9, 0xb9, 0xba, 0xb9, 0xba, 0xb9, 0xba, 0xc9, 0xca, 0xc9, 0xca, 0xc9, 0xca, 0xf9, 0xfa, 0xf9, 0xfa, 0xf9, 0xfa, 0x8f, 0x8f, 0x8f, 0x8f, 0x8f, 0x8f, 0xad1, 0xad0, 0xad1, 0xad0, 0xad1, 0xad0)
	m[4] = lgP(6, 0x110, 0x111, 0x112, 0x113, 0x8f, 0x82, 0x110, 0x121, 0x122, 0x123, 0x8f, 0x82, 0x110, 0x111, 0x112, 0x113, 0x8f, 0x82, 0x110, 0x121, 0x122, 0x123, 0x8f, 0x82, 0x110, 0x111, 0x112, 0x113, 0x8f, 0x82, 0x110, 0x121, 0x122, 0x123, 0x8f, 0x82)
	for i := 5; i < 15; i++ {
		m[i] = lgP(1, lgSkip)
	}
	m[5] = lgP(6, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0xc6, lgSkip, lgSkip, lgSkip, lgSkip, 0xf0, 0x8f, lgSkip, lgSkip, lgSkip, 0xf0, 0x8f, 0xf1, lgSkip, lgSkip, 0xf0, 0x8f, 0xf1, 0xf2, lgSkip, 0xf0, 0x8f, 0xf1, 0xf2, 0xf3, 0xf0, 0x8f, 0xf1, 0xf2, 0xf3, 0xf4)
	m[6] = lgP(6, 0xac1, 0x8f, 0xac2, 0x180, 0xb8, 0xf7, lgSkip, 0xac1, 0x8f, 0xac2, 0x191, 0xb8, lgSkip, lgSkip, 0xac1, 0x8f, 0xac2, 0x180, lgSkip, lgSkip, lgSkip, 0xac1, 0x8f, 0xac2, lgSkip, lgSkip, lgSkip, lgSkip, 0xac1, 0x8f, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0xac1)
	m[7] = lgP(6, 0xfc, 0xbb, 0xef, 0xac3, 0x8f, 0x92, 0xbb, 0xfe, 0xac3, 0x8f, 0x92, lgSkip, 0xef, 0xac3, 0x8f, 0x92, lgSkip, lgSkip, 0xac3, 0x8f, 0x92, lgSkip, lgSkip, lgSkip, 0x8f, 0x92, lgSkip, lgSkip, lgSkip, lgSkip, 0x92, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip)
	m[8] = lgP(6, 0xcd, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0x8f, 0x105, lgSkip, lgSkip, lgSkip, lgSkip, 0x104, 0x8f, 0x105, lgSkip, lgSkip, lgSkip, 0x103, 0x104, 0x8f, 0x105, lgSkip, lgSkip, 0x102, 0x103, 0x104, 0x8f, 0x105, lgSkip, 0x101, 0x102, 0x103, 0x104, 0x8f, 0x105)
	m[9] = lgP(6, 0x8f, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, lgSkip, 0xf2, 0xf3, 0xf4, 0xf5, lgSkip, lgSkip, 0xf3, 0xf4, 0xf5, lgSkip, lgSkip, lgSkip, 0xf4, 0xf5, lgSkip, lgSkip, lgSkip, lgSkip, 0xf5, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip)
	m[10] = lgP(6, 0xe7, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0xf7, 0xe7, lgSkip, lgSkip, lgSkip, lgSkip, 0xb8, 0xf7, 0xe7, lgSkip, lgSkip, lgSkip, 0x191, 0xb8, 0xf7, 0xe7, lgSkip, lgSkip, 0xac2, 0x180, 0xb8, 0xf7, 0xe7, lgSkip, 0x8f, 0xac2, 0x191, 0xb8, 0xf7, 0xe7)
	m[11] = lgP(6, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0xec, lgSkip, lgSkip, lgSkip, lgSkip, 0xec, 0xfc, lgSkip, lgSkip, lgSkip, 0xec, 0xfc, 0xbb, lgSkip, lgSkip, 0xec, 0xfc, 0xbb, 0xfe, lgSkip, 0xec, 0xfc, 0xbb, 0xef, 0xac3, 0xec, 0xfc, 0xbb, 0xfe, 0xac3, 0x8f)
	m[12] = lgP(6, 0x100, 0x101, 0x102, 0x103, 0x104, 0x8f, lgSkip, 0x100, 0x101, 0x102, 0x103, 0x104, lgSkip, lgSkip, 0x100, 0x101, 0x102, 0x103, lgSkip, lgSkip, lgSkip, 0x100, 0x101, 0x102, lgSkip, lgSkip, lgSkip, lgSkip, 0x100, 0x101, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0x100)
	m[13] = lgP(6, 0x8f, 0xf1, 0xf2, 0xf3, 0xf4, 0xae0, 0xf1, 0xf2, 0xf3, 0xf4, 0xae0, 0xfc, 0xf2, 0xf3, 0xf4, 0xae0, 0xfc, 0xbb, 0xf3, 0xf4, 0xae0, 0xfc, 0xbb, 0xfe, 0xf4, 0xae0, 0xfc, 0xbb, 0xef, 0xac3, 0xae0, 0xfc, 0xbb, 0xfe, 0xac3, 0x8f)
	m[14] = lgP(6, 0xae1, 0x101, 0x102, 0x103, 0x104, 0x8f, 0xf7, 0xae1, 0x101, 0x102, 0x103, 0x104, 0xb8, 0xf7, 0xae1, 0x101, 0x102, 0x103, 0x191, 0xb8, 0xf7, 0xae1, 0x101, 0x102, 0xac2, 0x180, 0xb8, 0xf7, 0xae1, 0x101, 0x8f, 0xac2, 0x191, 0xb8, 0xf7, 0xae1)
	m[15] = lgP(1, lgSkip)
	return m
}

func lgWaterEdges() []lgPattern {
	w := make([]lgPattern, 16)
	w[0] = lgP(1, lgSkip)
	w[1] = lgP(6, 0xa9, 0xa9, 0xa9, 0xa9, 0xa9, 0xa9, 0xb9, 0xba, 0xb9, 0xba, 0xb9, 0xba, 0xc9, 0xca, 0xc9, 0xca, 0xc9, 0xca, 0x22e, 0x22f, 0x22e, 0x22f, 0x22e, 0x22f, 0x23e, 0x23f, 0x23e, 0x23f, 0x23e, 0x23f, 0x24e, 0x24f, 0x24e, 0x24f, 0x24e, 0x24f)
	w[2] = lgP(6, 0x110, 0x111, 0x112, 0x107, 0x108, 0x109, 0x110, 0x121, 0x122, 0x117, 0x118, 0x119, 0x110, 0x111, 0x112, 0x107, 0x108, 0x109, 0x110, 0x121, 0x122, 0x117, 0x118, 0x119, 0x110, 0x111, 0x112, 0x107, 0x108, 0x109, 0x110, 0x121, 0x122, 0x117, 0x118, 0x119)
	w[3] = lgP(6, 0x10e, 0x10f, 0x10e, 0x10f, 0x10e, 0x10f, 0x11e, 0x11f, 0x11e, 0x11f, 0x11e, 0x11f, 0x12e, 0x12f, 0x12e, 0x12f, 0x12e, 0x12f, 0x98, 0x99, 0x98, 0x99, 0x98, 0x99, 0xbe, 0xbf, 0xbe, 0xbf, 0xbe, 0xbf, 0xa8, 0xa8, 0xa8, 0xa8, 0xa8, 0xa8)
	w[4] = lgP(6, 0x1cd, 0x1ce, 0x1cf, 0x232, 0x233, 0xd5, 0x1dd, 0x1de, 0x1df, 0x242, 0x243, 0xd5, 0x1cd, 0x1ce, 0x1cf, 0x232, 0x233, 0xd5, 0x1dd, 0x1de, 0x1df, 0x242, 0x243, 0xd5, 0x1cd, 0x1ce, 0x1cf, 0x232, 0x233, 0xd5, 0x1dd, 0x1de, 0x1df, 0x242, 0x243, 0xd5)
	for i := 5; i < 9; i++ {
		w[i] = lgP(1, lgSkip)
	}
	w[5] = lgP(6, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0xec, lgSkip, lgSkip, lgSkip, lgSkip, 0xec, 0xfc, lgSkip, lgSkip, lgSkip, 0xec, 0xfc, 0xbb, lgSkip, lgSkip, 0xec, 0xfc, 0xbb, 0xfe, lgSkip, 0xec, 0xfc, 0xbb, 0xef, 0x126, 0xec, 0xfc, 0xbb, 0xfe, 0x126, 0x127)
	w[6] = lgP(6, 0x100, 0x101, 0x102, 0x103, 0x131, 0x132, lgSkip, 0x100, 0x101, 0x102, 0x103, 0x131, lgSkip, lgSkip, 0x100, 0x101, 0x102, 0x103, lgSkip, lgSkip, lgSkip, 0x100, 0x101, 0x102, lgSkip, lgSkip, lgSkip, lgSkip, 0x100, 0x101, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0x100)
	w[7] = lgP(6, 0x3cd, 0x3bd, 0xf2, 0xf3, 0xf4, 0xf5, 0x3bd, 0xf2, 0xf3, 0xf4, 0xf5, lgSkip, 0xf2, 0xf3, 0xf4, 0xf5, lgSkip, lgSkip, 0xf3, 0xf4, 0xf5, lgSkip, lgSkip, lgSkip, 0xf4, 0xf5, lgSkip, lgSkip, lgSkip, lgSkip, 0xf5, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip)
	w[8] = lgP(6, 0xe7, lgSkip, lgSkip, lgSkip, lgSkip, lgSkip, 0xf7, 0xe7, lgSkip, lgSkip, lgSkip, lgSkip, 0xb8, 0xf7, 0xe7, lgSkip, lgSkip, lgSkip, 0x191, 0xb8, 0xf7, 0xe7, lgSkip, lgSkip, 0x236, 0x180, 0xb8, 0xf7, 0xe7, lgSkip, 0x235, 0x236, 0x191, 0xb8, 0xf7, 0xe7)
	w[9] = lgP(6, 0xfc, 0xbb, 0xfe, 0x126, 0x127, 0x128, 0xbb, 0xfe, 0x126, 0x127, 0x128, 0x142, 0xfe, 0x126, 0x127, 0x128, 0x142, 0x142, 0x126, 0x127, 0x128, 0x142, 0x142, 0x142, 0x127, 0x128, 0x142, 0x142, 0x142, 0x142, 0x128, 0x142, 0x142, 0x142, 0x142, 0x142)
	w[10] = lgP(6, 0x133, 0x142, 0x142, 0x142, 0x142, 0x142, 0x132, 0x133, 0x142, 0x142, 0x142, 0x142, 0x131, 0x132, 0x133, 0x142, 0x142, 0x142, 0x103, 0x131, 0x132, 0x133, 0x142, 0x142, 0x102, 0x103, 0x131, 0x132, 0x133, 0x142, 0x101, 0x102, 0x103, 0x131, 0x132, 0x133)
	w[11] = lgP(6, 0x142, 0x142, 0x142, 0x142, 0x142, 0x3cc, 0x142, 0x142, 0x142, 0x142, 0x3cc, 0x3cd, 0x142, 0x142, 0x142, 0x3cc, 0x3cd, 0x3bd, 0x142, 0x142, 0x3cc, 0x3cd, 0x3bd, 0xf2, 0x142, 0x3cc, 0x3cd, 0x3bd, 0xf2, 0xf3, 0x3cc, 0x3cd, 0x3bd, 0xf2, 0xf3, 0xf4)
	w[12] = lgP(6, 0x234, 0x235, 0x236, 0x191, 0xb8, 0xf7, 0x142, 0x234, 0x235, 0x236, 0x191, 0xb8, 0x142, 0x142, 0x234, 0x235, 0x236, 0x191, 0x142, 0x142, 0x142, 0x234, 0x235, 0x236, 0x142, 0x142, 0x142, 0x142, 0x234, 0x235, 0x142, 0x142, 0x142, 0x142, 0x142, 0x234)
	w[13] = lgP(6, 0xfc, 0xbb, 0xfe, 0x126, 0x127, 0x721, 0xbb, 0xfe, 0x126, 0x127, 0x721, 0x3cd, 0xfe, 0x126, 0x127, 0x721, 0x3cd, 0x3bd, 0x126, 0x127, 0x721, 0x3cd, 0x3bd, 0xf2, 0x127, 0x721, 0x3cd, 0x3bd, 0xf2, 0xf3, 0x721, 0x3cd, 0x3bd, 0xf2, 0xf3, 0xf4)
	w[14] = lgP(6, 0x720, 0x235, 0x236, 0x191, 0xb8, 0xf7, 0x132, 0x720, 0x235, 0x236, 0x191, 0xb8, 0x131, 0x132, 0x720, 0x235, 0x236, 0x191, 0x103, 0x131, 0x132, 0x720, 0x235, 0x236, 0x102, 0x103, 0x131, 0x132, 0x720, 0x235, 0x101, 0x102, 0x103, 0x131, 0x132, 0x720)
	w[15] = lgP(6, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142, 0x142)
	return w
}

type lgGenFile struct {
	Name string
	Text string
}

func buildLevelGenFiles(g *levelGenTool, prefix string, links bool) ([]lgGenFile, string, error) {
	if g.W%64 != 0 || g.H%64 != 0 {
		return nil, "", fmt.Errorf("Map width and height must both be multiples of 64.")
	}
	cols, rows := g.W/64, g.H/64
	levels := paintLevelGenWorld(g)
	files := make([]lgGenFile, 0, cols*rows+1)
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			name := lgLevelName(col, row, cols, rows)
			var linkLines []string
			if links {
				if col > 0 {
					linkLines = append(linkLines, fmt.Sprintf("LINK %s.nw 0 0 1 64 61 playery", lgLevelStem(prefix, lgLevelName(col-1, row, cols, rows))))
				}
				if col+1 < cols {
					linkLines = append(linkLines, fmt.Sprintf("LINK %s.nw 63 0 1 64 0 playery", lgLevelStem(prefix, lgLevelName(col+1, row, cols, rows))))
				}
				if row > 0 {
					linkLines = append(linkLines, fmt.Sprintf("LINK %s.nw 0 0 64 1 playerx 61", lgLevelStem(prefix, lgLevelName(col, row-1, cols, rows))))
				}
				if row+1 < rows {
					linkLines = append(linkLines, fmt.Sprintf("LINK %s.nw 0 63 64 1 playerx 0", lgLevelStem(prefix, lgLevelName(col, row+1, cols, rows))))
				}
			}
			stem := lgLevelStem(prefix, name)
			files = append(files, lgGenFile{Name: stem + ".nw", Text: lgLevelText(levels[row*cols+col], linkLines)})
		}
	}
	gmapName := levelGenGmapName(prefix)
	var names []string
	for row := 0; row < rows; row++ {
		var rowNames []string
		for col := 0; col < cols; col++ {
			rowNames = append(rowNames, fmt.Sprintf("\"%s.nw\"", lgLevelStem(prefix, lgLevelName(col, row, cols, rows))))
		}
		names = append(names, strings.Join(rowNames, ","))
	}
	files = append(files, lgGenFile{Name: gmapName + ".gmap", Text: "GRMAP001\r\nWIDTH " + fmt.Sprint(cols) + "\r\nHEIGHT " + fmt.Sprint(rows) + "\r\nLEVELNAMES\r\n" + strings.Join(names, "\r\n") + "\r\nLEVELNAMESEND\r\n"})
	return files, gmapName, nil
}

func writeLevelGenFiles(dir string, files []lgGenFile) error {
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f.Name), []byte(f.Text), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func levelGenZip(files []lgGenFile) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f.Name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.Text)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
