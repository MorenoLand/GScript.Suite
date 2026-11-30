package app

import (
	"encoding/binary"
	"image"
	"runtime"
	"sync"
	"sync/atomic"
)

// particleSprite is one unrotated additive sprite waiting to be painted.
type particleSprite struct {
	texels         []uint32
	size           image.Point
	cx, cy, zx, zy float64
	area           image.Rectangle
}

// particleScratch holds the buffers one painting worker reuses between sprites.
type particleScratch struct {
	columns []particleSpan
	line    []uint32
}

// addParticleSprites paints the sprites in order, sharing horizontal bands of the image between processors when there is enough to cover.
func addParticleSprites(img *image.RGBA, sprites []particleSprite) {
	covered, height := 0, img.Rect.Dy()
	for _, s := range sprites {
		covered += s.area.Dx() * s.area.Dy()
	}
	workers := runtime.GOMAXPROCS(0)
	if workers < 2 || covered < 1<<19 {
		var scratch particleScratch
		for i := range sprites {
			addParticleSprite(img, &sprites[i], 0, height, &scratch)
		}
		return
	}
	var next atomic.Int32
	var wait sync.WaitGroup
	bands := workers * 4
	for range workers {
		wait.Go(func() {
			var scratch particleScratch
			for band := int(next.Add(1)) - 1; band < bands; band = int(next.Add(1)) - 1 {
				for i := range sprites {
					addParticleSprite(img, &sprites[i], band*height/bands, (band+1)*height/bands, &scratch)
				}
			}
		})
	}
	wait.Wait()
}

// addParticleSprite additively paints the rows of a sprite between top and bottom, adding all four channels of a pixel at once with saturation.
func addParticleSprite(img *image.RGBA, sprite *particleSprite, top, bottom int, scratch *particleScratch) {
	from, to := max(top, sprite.area.Min.Y), min(bottom, sprite.area.Max.Y)
	if from >= to {
		return
	}
	size, zx, zy := sprite.size, sprite.zx, sprite.zy
	halfW, halfH, start := float64(size.X)/2, float64(size.Y)/2, 0
	smooth := particleEnlarged(zx, zy)
	columns := scratch.columns[:0]
	for x := sprite.area.Min.X; x < sprite.area.Max.X; x++ {
		if u := (float64(x) + 0.5 - sprite.cx) / zx; u >= -halfW && u < halfW {
			if len(columns) == 0 {
				start = x
			}
			columns = append(columns, particleAxis(u+halfW, size.X, smooth))
		}
	}
	scratch.columns = columns
	if len(columns) == 0 {
		return
	}
	if cap(scratch.line) < size.X {
		scratch.line = make([]uint32, size.X)
	}
	line, held := scratch.line[:size.X], particleSpan{-1, -1, 0}
	left, right := min(columns[0].i, columns[len(columns)-1].i), max(columns[0].j, columns[len(columns)-1].j)
	for y := from; y < to; y++ {
		v := (float64(y) + 0.5 - sprite.cy) / zy
		if v < -halfH || v >= halfH {
			continue
		}
		at := particleAxis(v+halfH, size.Y, smooth)
		source := sprite.texels[at.i*size.X:][:size.X]
		if smooth {
			if at != held {
				lower := sprite.texels[at.j*size.X:][:size.X]
				for x := left; x <= right; x++ {
					line[x] = particleLerp(source[x], lower[x], at.t)
				}
				held = at
			}
			source = line
		}
		row := img.Pix[y*img.Stride+start*4:][:len(columns)*4]
		for i, column := range columns {
			pixel := row[i*4 : i*4+4 : i*4+4]
			d := binary.LittleEndian.Uint32(pixel)
			if d == 0xffffffff {
				continue
			}
			s := source[column.i]
			if smooth {
				s = particleLerp(s, source[column.j], column.t)
			}
			if s == 0 {
				continue
			}
			sum := (d&0x7f7f7f7f + s&0x7f7f7f7f) ^ ((d ^ s) & 0x80808080)
			over := (d&s | (d|s)&^sum) & 0x80808080
			binary.LittleEndian.PutUint32(pixel, sum|over>>7*0xff)
		}
	}
}
