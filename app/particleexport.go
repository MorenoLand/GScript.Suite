package app

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/particle"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func (a *App) drawParticleExport(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(390))
	h := c.Gtx.Metric.Dp(unit.Dp(370))
	r := image.Rect(window.Min.X+(window.Dx()-w)/2, window.Min.Y+(window.Dy()-h)/2, window.Min.X+(window.Dx()-w)/2+w, window.Min.Y+(window.Dy()-h)/2+h)
	ui.MarkRect("peExpDialog", r)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x24, G: 0x24, B: 0x24, A: 255})
	ui.Stroke(c.Ops(), r, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 255})
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+39)
	ui.Fill(c.Ops(), title, color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255})
	ui.Fill(c.Ops(), image.Rect(title.Min.X, title.Max.Y-1, title.Max.X, title.Max.Y), color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 255})
	ui.DrawIcon(c.Ops(), a.icon("file-import", iconWhite), image.Rect(title.Min.X+12, title.Min.Y+12, title.Min.X+28, title.Min.Y+28))
	c.TextMid(image.Rect(title.Min.X+36, title.Min.Y, title.Max.X-10, title.Max.Y), "Export Particle Animation", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	fieldX := r.Min.X + 140
	fieldW := r.Max.X - 15 - fieldX
	y := title.Max.Y + 15
	inputField := func(id, def string, width int) string {
		ir := image.Rect(fieldX, y, fieldX+width, y+24)
		ui.Fill(c.Ops(), ir, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 255})
		ui.Stroke(c.Ops(), ir, 1, color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255})
		v, _ := c.Input(a.input(id), image.Rect(ir.Min.X+5, ir.Min.Y, ir.Max.X-4, ir.Max.Y), def, "")
		return v
	}
	labelAt := func(text string, ly int) {
		c.Text(image.Rect(r.Min.X+15, ly, fieldX-6, ly+18), text, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
	}
	formats := []string{"WebM video", "Animated GIF", "Animated PNG (smooth alpha)"}
	labelAt("Format", y+6)
	a.dropdownButton(c, "peExpFormat", image.Rect(fieldX, y, r.Max.X-15, y+30), formats[a.peFormat], formats, a.peFormat, func(i int) { a.peFormat = i })
	y += 39
	labelAt("Length (seconds)", y+3)
	duration := inputField("peExpDuration", "3", fieldW)
	y += 33
	labelAt("Frame rate", y+6)
	fpsNames := []string{"24 FPS", "30 FPS", "60 FPS"}
	fpsIdx := 0
	switch a.peFPS {
	case 24:
		fpsIdx = 0
	case 60:
		fpsIdx = 2
	default:
		fpsIdx = 1
	}
	a.dropdownButton(c, "peExpFPS", image.Rect(fieldX, y, r.Max.X-15, y+30), fpsNames[fpsIdx], fpsNames, fpsIdx, func(i int) { a.peFPS = []int{24, 30, 60}[i] })
	y += 39
	labelAt("Width", y+3)
	width := inputField("peExpWidth", "800", fieldW)
	y += 33
	labelAt("Height", y+3)
	height := inputField("peExpHeight", "600", fieldW)
	y += 33
	labelAt("Background", y+6)
	bgNames := []string{"Transparent", "Canvas color"}
	bgIdx := 0
	if a.peBgCanvas {
		bgIdx = 1
	}
	a.dropdownButton(c, "peExpBg", image.Rect(fieldX, y, r.Max.X-15, y+30), bgNames[bgIdx], bgNames, bgIdx, func(i int) { a.peBgCanvas = i == 1 })
	y += 41
	labelAt("Frame to particles", y-2)
	cropRect := image.Rect(fieldX, y+2, fieldX+14, y+15)
	ui.Fill(c.Ops(), cropRect, c.Th.InputBg)
	ui.Stroke(c.Ops(), cropRect, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
	if a.peCrop {
		ui.CheckMark(c.Ops(), cropRect, iconWhite)
	}
	if info, reg := a.area("peExpCrop").Update(c.Gtx, image.Rect(fieldX, y, r.Max.X-15, y+20), pointer.CursorPointer); info.Clicked {
		a.peCrop = !a.peCrop
		reg()
	} else {
		reg()
	}
	y += 30
	statusRect := image.Rect(r.Min.X+14, y, r.Max.X-14, y+30)
	if a.peStatus != "" {
		c.Text(statusRect, a.peStatus, c.Metrics.SmallSize, color.NRGBA{R: 0x99, G: 0xaa, B: 0xdd, A: 255}, ui.AlignStart)
	}
	footerY := r.Max.Y - 39
	ui.Fill(c.Ops(), image.Rect(r.Min.X, footerY-8, r.Max.X, footerY-7), color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 255})
	cancelW := c.Gtx.Metric.Dp(unit.Dp(57))
	exportW := c.Gtx.Metric.Dp(unit.Dp(61))
	exportX := r.Max.X - 15 - exportW
	cancelX := exportX - 7 - cancelW
	cancelR := image.Rect(cancelX, footerY, cancelX+cancelW, footerY+28)
	exportR := image.Rect(exportX, footerY, exportX+exportW, footerY+28)
	ui.MarkRect("peExpCancel", cancelR)
	ui.MarkRect("peExpStart", exportR)
	if c.Button(a.bs("peExpCancel"), cancelR, "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog, Disabled: a.peBusy}) {
		if !a.peBusy {
			a.showParticleExp = false
		}
	}
	if c.Button(a.bs("peExpStart"), exportR, "Export", ui.ButtonOptions{Kind: ui.ButtonDialog, Disabled: a.peBusy}) {
		if !a.peBusy {
			a.beginParticleExport(duration, width, height)
		}
	}
}

// peCrop is tracked separately from the checkbox state.
func (a *App) initParticleExport() {
	a.peFormat = 0
	a.peFPS = 30
	a.peCrop = true
	a.peStatus = ""
	a.peBusy = false
	a.showParticleExp = true
}

func (a *App) beginParticleExport(durationS, widthS, heightS string) {
	if a.tool.particle.system == nil {
		a.peStatus = "No particle system loaded."
		return
	}
	duration, err1 := strconv.ParseFloat(strings.TrimSpace(durationS), 64)
	w, err2 := strconv.Atoi(strings.TrimSpace(widthS))
	h, err3 := strconv.Atoi(strings.TrimSpace(heightS))
	if err1 != nil || err2 != nil || err3 != nil || duration <= 0 || w < 32 || h < 32 {
		a.peStatus = "Enter valid export values."
		return
	}
	if duration > 120 {
		duration = 120
	}
	if w > 3840 {
		w = 3840
	}
	if h > 2160 {
		h = 2160
	}
	if a.peFPS < 1 || a.peFPS > 60 {
		a.peFPS = 30
	}
	cfg := a.tool.particle.system.Config
	bg := color.NRGBA{}
	if a.peBgCanvas {
		bg = color.NRGBA{R: 0, G: 0x64, B: 0, A: 255}
	}
	format := a.peFormat
	crop := a.peCrop
	fps := a.peFPS
	a.peBusy = true
	a.peStatus = "Rendering frames..."
	go func() {
		frames, err := renderParticleFrames(cfg, w, h, fps, duration, bg, crop, func(done, total int) {
			a.queueUI(func() {
				a.peStatus = fmt.Sprintf("Rendering frame %d/%d", done, total)
				a.win.Invalidate()
			})
		})
		if err != nil {
			a.queueUI(func() {
				a.peStatus = err.Error()
				a.peBusy = false
				a.win.Invalidate()
			})
			return
		}
		var data []byte
		var ext string
		switch format {
		case 1:
			data, err = encodeGIF(frames, fps)
			ext = "gif"
		case 2:
			data, err = encodeAPNG(frames, fps)
			ext = "png"
		case 0:
			if runtime.GOOS == "js" {
				pngs, perr := framesToPNG(frames)
				if perr == nil {
					a.webmTarget = 1
					if webMExportJS(w, h, fps, pngs, nil, "particle-effect.webm") {
						a.queueUI(func() {
							a.peStatus = "Encoding WebM..."
							a.win.Invalidate()
						})
						return
					}
				}
				if perr != nil {
					err = perr
				} else {
					err = errors.New("WebM export is not available in this build.")
				}
			} else {
				data, err = encodeWebM(frames, fps)
				ext = "webm"
			}
		}
		if err != nil {
			a.queueUI(func() {
				a.peStatus = err.Error()
				a.peBusy = false
				a.win.Invalidate()
			})
			return
		}
		name := "particle-effect." + ext
		if runtime.GOOS == "js" {
			downloadFile(name, data)
			a.queueUI(func() {
				a.peStatus = "Saved " + name
				a.peBusy = false
				a.showParticleExp = false
				a.win.Invalidate()
			})
			return
		}
		if a.explorer == nil {
			a.queueUI(func() {
				a.peStatus = "File dialog unavailable."
				a.peBusy = false
				a.win.Invalidate()
			})
			return
		}
		wc, err := a.explorer.CreateFile(name)
		if err == nil && wc != nil {
			_, werr := wc.Write(data)
			cerr := wc.Close()
			if werr != nil {
				err = werr
			} else if cerr != nil {
				err = cerr
			}
		} else if err == nil {
			err = errors.New("file dialog cancelled")
		}
		a.queueUI(func() {
			if err != nil {
				a.peStatus = err.Error()
			} else {
				a.peStatus = "Saved " + name
				a.showParticleExp = false
			}
			a.peBusy = false
			a.win.Invalidate()
		})
	}()
}

type peFrame struct {
	rect image.Rectangle
	img  *image.RGBA
}

func renderParticleFrames(cfg particle.Config, w, h, fps int, duration float64, bg color.NRGBA, crop bool, progress func(done, total int)) ([]peFrame, error) {
	frames, _, _, err := recordParticles(cfg, w, h, fps, duration, bg, crop, 0, progress)
	return frames, err
}

// recordParticles runs an effect with its emitter in the middle of the stage and returns the frames, the stage area they show and the most particles alive at once.
func recordParticles(cfg particle.Config, w, h, fps int, duration float64, bg color.NRGBA, crop bool, budget int, progress func(done, total int)) ([]peFrame, image.Rectangle, int, error) {
	count := max(1, int(math.Round(duration*float64(fps))))
	sys := particle.NewAt(cfg, 0, 0)
	sys.ScreenW, sys.ScreenH = float64(w), float64(h)
	full := image.NewRGBA(image.Rect(0, 0, w, h))
	shots := make([]*image.RGBA, count)
	union, peak, held := image.Rectangle{}, 0, 0
	for i := range count {
		sys.Step(1 / float64(fps))
		clear(full.Pix)
		drawParticles(full, sys, float64(w)/2, float64(h)/2, 1)
		peak = max(peak, sys.Count())
		if bounds := alphaBounds(full); !bounds.Empty() {
			shots[i] = image.NewRGBA(bounds)
			draw.Draw(shots[i], bounds, full, bounds.Min, draw.Src)
			union, held = union.Union(bounds), held+len(shots[i].Pix)
		}
		if budget > 0 && held > budget {
			return nil, image.Rectangle{}, peak, fmt.Errorf("After %d of %d frames the effect already fills %d MB; lower seconds, fps or the size.", i+1, count, held/1000000)
		}
		if progress != nil && (i%4 == 0 || i == count-1) {
			progress(i+1, count)
		}
		if i%4 == 3 {
			time.Sleep(time.Millisecond)
		}
	}
	box := image.Rect(0, 0, w, h)
	if crop && !union.Empty() {
		box = union.Inset(-8).Intersect(box)
	}
	if size := count * box.Dx() * box.Dy() * 4; budget > 0 && size > budget {
		return nil, box, peak, fmt.Errorf("%d frames of %dx%d is too much to hold in memory; lower seconds, fps or the size.", count, box.Dx(), box.Dy())
	}
	out := make([]peFrame, count)
	for i, shot := range shots {
		dst := image.NewRGBA(image.Rect(0, 0, box.Dx(), box.Dy()))
		fillRGBA(dst, bg)
		if shot != nil {
			draw.Draw(dst, shot.Rect.Sub(box.Min), shot, shot.Rect.Min, draw.Over)
		}
		out[i] = peFrame{rect: dst.Rect, img: dst}
	}
	return out, box, peak, nil
}

func fillRGBA(dst *image.RGBA, bg color.NRGBA) {
	if bg.A == 0 {
		clear(dst.Pix)
		return
	}
	for i := 0; i < len(dst.Pix); i += 4 {
		dst.Pix[i] = bg.R
		dst.Pix[i+1] = bg.G
		dst.Pix[i+2] = bg.B
		dst.Pix[i+3] = bg.A
	}
}

func blendPremul(dst, src []byte) {
	sa := uint32(src[3])
	if sa == 0 {
		return
	}
	da := uint32(dst[3])
	outA := sa + da*(255-sa)/255
	if outA == 0 {
		return
	}
	dst[0] = uint8((uint32(src[0])*sa + uint32(dst[0])*da*(255-sa)/255) / outA)
	dst[1] = uint8((uint32(src[1])*sa + uint32(dst[1])*da*(255-sa)/255) / outA)
	dst[2] = uint8((uint32(src[2])*sa + uint32(dst[2])*da*(255-sa)/255) / outA)
	dst[3] = uint8(outA)
}

func alphaBounds(img *image.RGBA) image.Rectangle {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, -1, -1
	for y := 0; y < b.Dy(); y++ {
		row := img.Pix[y*img.Stride:]
		for x := 0; x < b.Dx(); x++ {
			if row[x*4+3] > 8 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

func quantizeGIF(img *image.RGBA) *image.Paletted {
	type cc struct {
		r, g, b uint8
		count   int
	}
	counts := map[uint32]*cc{}
	for i := 0; i < len(img.Pix); i += 4 {
		a := img.Pix[i+3]
		if a < 16 {
			continue
		}
		straight := func(v uint8) uint8 { return uint8(min(255, int(v)*255/int(a))) }
		r, g, b := straight(img.Pix[i]), straight(img.Pix[i+1]), straight(img.Pix[i+2])
		key := uint32(r)<<16 | uint32(g)<<8 | uint32(b)
		e := counts[key]
		if e == nil {
			e = &cc{r: r, g: g, b: b}
			counts[key] = e
		}
		e.count++
	}
	list := make([]*cc, 0, len(counts))
	for _, e := range counts {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].count > list[j].count })
	if len(list) > 63 {
		list = list[:63]
	}
	pal := make(color.Palette, 1, len(list)+1)
	pal[0] = color.NRGBA{}
	lookup := map[uint32]uint8{}
	for i, e := range list {
		pal = append(pal, color.NRGBA{R: e.r, G: e.g, B: e.b, A: 255})
		lookup[uint32(e.r)<<16|uint32(e.g)<<8|uint32(e.b)] = uint8(i + 1)
	}
	b := img.Bounds()
	out := image.NewPaletted(b, pal)
	nearest := map[uint32]uint8{}
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			i := y*img.Stride + x*4
			a := img.Pix[i+3]
			if a < 16 {
				out.SetColorIndex(x, y, 0)
				continue
			}
			straight := func(v uint8) uint8 { return uint8(min(255, int(v)*255/int(a))) }
			r, g, bl := straight(img.Pix[i]), straight(img.Pix[i+1]), straight(img.Pix[i+2])
			key := uint32(r)<<16 | uint32(g)<<8 | uint32(bl)
			if idx, ok := lookup[key]; ok {
				out.SetColorIndex(x, y, idx)
				continue
			}
			if idx, ok := nearest[key]; ok {
				out.SetColorIndex(x, y, idx)
				continue
			}
			best, dist := 1, math.MaxFloat64
			for pi := 1; pi < len(pal); pi++ {
				c := pal[pi].(color.NRGBA)
				dr, dg, db := float64(int(r)-int(c.R)), float64(int(g)-int(c.G)), float64(int(bl)-int(c.B))
				d := dr*dr + dg*dg + db*db
				if d < dist {
					dist = d
					best = pi
				}
			}
			nearest[key] = uint8(best)
			out.SetColorIndex(x, y, uint8(best))
		}
	}
	return out
}

func encodeGIF(frames []peFrame, fps int) ([]byte, error) {
	g := &gif.GIF{LoopCount: 0}
	delay := 100 / max(1, fps)
	if delay < 2 {
		delay = 2
	}
	for _, f := range frames {
		if f.img == nil {
			return nil, errors.New("empty frame")
		}
		g.Image = append(g.Image, quantizeGIF(f.img))
		g.Delay = append(g.Delay, delay)
		g.Disposal = append(g.Disposal, gif.DisposalBackground)
		time.Sleep(time.Millisecond)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func pngChunk(typ string, data []byte) []byte {
	out := make([]byte, 12+len(data))
	binary.BigEndian.PutUint32(out[0:], uint32(len(data)))
	copy(out[4:], typ)
	copy(out[8:], data)
	crc := crc32.NewIEEE()
	crc.Write(out[4 : 8+len(data)])
	binary.BigEndian.PutUint32(out[8+len(data):], crc.Sum32())
	return out
}

func be16(v int) []byte { return []byte{byte(v >> 8), byte(v)} }
func be32(v int) []byte { return []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)} }

func framesToPNG(frames []peFrame) ([][]byte, error) {
	out := make([][]byte, 0, len(frames))
	for _, f := range frames {
		if f.img == nil {
			return nil, errors.New("empty frame")
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, f.img); err != nil {
			return nil, err
		}
		out = append(out, buf.Bytes())
	}
	return out, nil
}

func encodeWebM(frames []peFrame, fps int) ([]byte, error) {
	if runtime.GOOS == "js" {
		return nil, errors.New("WebM export is not supported in the browser build; use GIF or Animated PNG.")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, errors.New("WebM export requires ffmpeg on PATH.")
	}
	dir, err := os.MkdirTemp("", "gsuite2-webm-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	for i, f := range frames {
		if f.img == nil {
			return nil, errors.New("empty frame")
		}
		name := filepath.Join(dir, fmt.Sprintf("frame%05d.png", i))
		out, err := os.Create(name)
		if err != nil {
			return nil, err
		}
		if err := png.Encode(out, f.img); err != nil {
			out.Close()
			return nil, err
		}
		out.Close()
	}
	outPath := filepath.Join(dir, "out.webm")
	cmd := exec.Command("ffmpeg", "-y", "-loglevel", "error", "-framerate", strconv.Itoa(max(1, fps)),
		"-i", filepath.Join(dir, "frame%05d.png"), "-c:v", "libvpx-vp9", "-pix_fmt", "yuva420p", outPath)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg: %w", err)
	}
	return os.ReadFile(outPath)
}

func encodeAPNG(frames []peFrame, fps int) ([]byte, error) {
	if len(frames) == 0 || frames[0].img == nil {
		return nil, errors.New("no frames")
	}
	w, h := frames[0].img.Bounds().Dx(), frames[0].img.Bounds().Dy()
	var out bytes.Buffer
	out.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10})
	out.Write(pngChunk("IHDR", append(append(be32(w), be32(h)...), 8, 6, 0, 0, 0)))
	out.Write(pngChunk("acTL", append(be32(len(frames)), be32(0)...)))
	seq := 0
	for i, f := range frames {
		fc := make([]byte, 0, 26)
		fc = append(fc, be32(seq)...)
		fc = append(fc, be32(w)...)
		fc = append(fc, be32(h)...)
		fc = append(fc, be32(0)...)
		fc = append(fc, be32(0)...)
		fc = append(fc, be16(max(1, 1000/fps))...)
		fc = append(fc, be16(1000)...)
		fc = append(fc, 0, 0)
		out.Write(pngChunk("fcTL", fc))
		seq++
		var raw bytes.Buffer
		for y := 0; y < h; y++ {
			raw.WriteByte(0)
			for x := 0; x < w; x++ {
				i4 := y*f.img.Stride + x*4
				a := f.img.Pix[i4+3]
				if a == 0 {
					raw.Write([]byte{0, 0, 0, 0})
					continue
				}
				r := uint8(uint32(f.img.Pix[i4]) * 255 / uint32(a))
				g := uint8(uint32(f.img.Pix[i4+1]) * 255 / uint32(a))
				b := uint8(uint32(f.img.Pix[i4+2]) * 255 / uint32(a))
				raw.Write([]byte{r, g, b, a})
			}
		}
		var z bytes.Buffer
		zw := zlib.NewWriter(&z)
		zw.Write(raw.Bytes())
		zw.Close()
		if i == 0 {
			out.Write(pngChunk("IDAT", z.Bytes()))
		} else {
			out.Write(pngChunk("fdAT", append(be32(seq), z.Bytes()...)))
			seq++
		}
	}
	out.Write(pngChunk("IEND", nil))
	return out.Bytes(), nil
}
