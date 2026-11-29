package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var ganiScales = []int{1, 2, 4, 8}
var ganiPads = []int{0, 4, 8, 16}

func (a *App) openGaniExport() {
	a.geFormat = 0
	a.geScale = 1
	a.gePad = 1
	a.geDir = -1
	a.geBg = 0
	a.geLoop = true
	a.geCrop = true
	a.geStatus = ""
	a.geBusy = false
	a.showGaniExport = true
}

func (a *App) drawGaniExport(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(340))
	rowH := c.Gtx.Metric.Dp(unit.Dp(30))
	h := c.Gtx.Metric.Dp(unit.Dp(384))
	r := image.Rect(window.Min.X+(window.Dx()-w)/2, window.Min.Y+(window.Dy()-h)/2, window.Min.X+(window.Dx()-w)/2+w, window.Min.Y+(window.Dy()-h)/2+h)
	ui.MarkRect("geDialog", r)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+40)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	ui.DrawIcon(c.Ops(), a.icon("file-import", iconWhite), image.Rect(title.Min.X+12, title.Min.Y+12, title.Min.X+28, title.Min.Y+28))
	c.TextMid(image.Rect(title.Min.X+36, title.Min.Y, title.Max.X-10, title.Max.Y), "Export Animation", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	x0 := r.Min.X + 22
	lx1 := r.Min.X + 120
	x1 := r.Max.X - 22
	y := title.Max.Y + 12
	row := func(label string) {
		c.Text(image.Rect(x0, y+6, lx1-4, y+24), label, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
	}
	selectRow := func(id string, values []string, sel int, cb func(int)) {
		a.dropdownButton(c, id, image.Rect(lx1, y, x1, y+rowH), values[sel], values, sel, cb)
		y += rowH + 10
	}
	row("Format:")
	formats := []string{"GIF (animated)", "MP4 (H.264)", "WebM (VP8/VP9)"}
	selectRow("geFormat", formats, a.geFormat, func(i int) { a.geFormat = i })
	row("Scale:")
	scales := []string{"1x (native)", "2x", "4x", "8x"}
	selectRow("geScale", scales, a.geScale, func(i int) { a.geScale = i })
	row("Direction:")
	dirs := []string{"Current", "Up", "Left", "Down", "Right"}
	dirIdx := 0
	if a.geDir >= 0 && a.geDir <= 3 {
		dirIdx = a.geDir + 1
	}
	selectRow("geDir", dirs, dirIdx, func(i int) { a.geDir = i - 1 })
	row("Padding:")
	pads := []string{"None", "4px", "8px", "16px"}
	selectRow("gePad", pads, a.gePad, func(i int) { a.gePad = i })
	row("Background:")
	bgs := []string{"Transparent", "Canvas background", "Black", "White"}
	selectRow("geBg", bgs, a.geBg, func(i int) { a.geBg = i })
	// Checkboxes.
	check := func(id, label string, value *bool) {
		box := image.Rect(x0, y, x0+16, y+16)
		ui.Fill(c.Ops(), box, c.Th.InputBg)
		ui.Stroke(c.Ops(), box, 1, c.Th.BorderLight)
		if *value {
			ui.CheckMark(c.Ops(), box, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		}
		ui.MarkRect(id, image.Rect(x0, y, x1, y+18))
		info, reg := a.area(id).Update(c.Gtx, image.Rect(x0, y, x1, y+18), pointer.CursorPointer)
		reg()
		if info.Clicked {
			*value = !*value
		}
		c.Text(image.Rect(x0+22, y, x1, y+18), label, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
		y += 28
	}
	check("geCrop", "Crop to visible pixels", &a.geCrop)
	check("geLoop", "Loop (GIF only)", &a.geLoop)
	y += 2
	if a.geStatus != "" {
		c.Text(image.Rect(x0, y, x1, y+34), a.geStatus, c.Metrics.SmallSize, color.NRGBA{R: 0xff, G: 0x88, B: 0x88, A: 255}, ui.AlignStart)
	}
	cancelW := c.Gtx.Metric.Dp(unit.Dp(80))
	exportW := c.Gtx.Metric.Dp(unit.Dp(84))
	gap := c.Gtx.Metric.Dp(unit.Dp(10))
	fy := r.Max.Y - c.Gtx.Metric.Dp(unit.Dp(44))
	cx := r.Min.X + (r.Dx()-(cancelW+gap+exportW))/2
	cancelR := image.Rect(cx, fy, cx+cancelW, fy+30)
	exportR := image.Rect(cx+cancelW+gap, fy, cx+cancelW+gap+exportW, fy+30)
	ui.MarkRect("geCancel", cancelR)
	ui.MarkRect("geExport", exportR)
	if c.Button(a.bs("geCancel"), cancelR, "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		if !a.geBusy {
			a.showGaniExport = false
		}
	}
	if c.Button(a.bs("geExport"), exportR, "Export", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		if !a.geBusy {
			a.beginGaniExport()
		}
	}
}

func (a *App) beginGaniExport() {
	an, gv, doc := a.activeGani()
	if an == nil || gv == nil || doc == nil {
		return
	}
	format := a.geFormat
	scale := ganiScales[clamp(a.geScale, 0, len(ganiScales)-1)]
	pad := ganiPads[clamp(a.gePad, 0, len(ganiPads)-1)]
	dir := gv.dir
	if a.geDir >= 0 && a.geDir <= 3 {
		dir = a.geDir
	}
	bg := color.NRGBA{}
	switch a.geBg {
	case 1:
		bg = color.NRGBA{R: 0, G: 0x64, B: 0, A: 255}
	case 2:
		bg = color.NRGBA{A: 255}
	case 3:
		bg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	crop := a.geCrop
	loop := a.geLoop
	name := strings.TrimPrefix(filepath.Base(doc.Title), "*")
	name = strings.TrimSuffix(name, filepath.Ext(name))
	if name == "" {
		name = "animation"
	}
	anim := an.Clone()
	a.geBusy = true
	a.geStatus = "Rendering frames..."
	go func() {
		frames, delays, err := renderGaniExportFrames(anim, dir, scale, pad, bg, crop)
		if err != nil {
			a.queueUI(func() {
				a.geStatus = err.Error()
				a.geBusy = false
				a.win.Invalidate()
			})
			return
		}
		var data []byte
		var ext string
		switch format {
		case 0:
			data, err = encodeGanGIF(frames, delays, loop)
			ext = "gif"
		case 1:
			if runtime.GOOS == "js" {
				err = fmt.Errorf("MP4 export requires the native build")
			} else {
				data, err = encodeGanMP4(anim, frames, delays)
				ext = "mp4"
			}
		case 2:
			if runtime.GOOS == "js" {
				pngs, perr := framesToPNG(frames)
				if perr != nil {
					err = perr
					break
				}
				a.webmTarget = 2
				if webMExportJS(frames[0].img.Bounds().Dx(), frames[0].img.Bounds().Dy(), 20, pngs, delays, name+".webm") {
					a.queueUI(func() {
						a.geStatus = "Encoding WebM..."
						a.win.Invalidate()
					})
					return
				}
				err = fmt.Errorf("WebM export is not available in this build")
			} else {
				data, err = encodeGanWebM(frames, delays)
				ext = "webm"
			}
		}
		if err != nil {
			a.queueUI(func() {
				a.geStatus = err.Error()
				a.geBusy = false
				a.win.Invalidate()
			})
			return
		}
		if runtime.GOOS == "js" {
			downloadFile(name+"."+ext, data)
			a.queueUI(func() {
				a.geStatus = "Saved " + name + "." + ext
				a.geBusy = false
				a.win.Invalidate()
			})
			return
		}
		filename := name + "." + ext
		a.saveBytesNative(filename, data)
		a.queueUI(func() {
			a.geStatus = "Exported " + filename
			a.geBusy = false
			a.win.Invalidate()
		})
	}()
}

func renderGaniExportFrames(an *gani.Animation, dir, scale, padding int, bg color.NRGBA, crop bool) ([]peFrame, []int, error) {
	if an == nil || len(an.Frames) == 0 {
		return nil, nil, fmt.Errorf("animation has no frames")
	}
	if dir < 0 || dir > 3 {
		dir = 2
	}
	images, bounds, union := make([]*image.RGBA, len(an.Frames)), make([]image.Rectangle, len(an.Frames)), image.Rectangle{}
	for i := range an.Frames {
		images[i], bounds[i] = gani.RenderFrame(an, i, dir, scale)
		union = union.Union(bounds[i])
	}
	if union.Empty() {
		union = image.Rect(-32, -32, 32, 32)
	}
	area := image.Rect(0, 0, max(1, union.Dx()*scale+2*padding), max(1, union.Dy()*scale+2*padding))
	layers := make([]*image.RGBA, len(images))
	visible := image.Rectangle{}
	for i, img := range images {
		layers[i] = image.NewRGBA(area)
		at := bounds[i].Min.Sub(union.Min).Mul(scale).Add(image.Pt(padding, padding))
		draw.Draw(layers[i], img.Bounds().Add(at), img, image.Point{}, draw.Over)
		visible = visible.Union(alphaBounds(layers[i]))
	}
	if crop && bg.A == 0 && !visible.Empty() {
		area = visible.Inset(-padding).Intersect(area)
	}
	frames := make([]peFrame, len(an.Frames))
	delays := make([]int, len(an.Frames))
	for i := range an.Frames {
		canvas := image.NewRGBA(image.Rect(0, 0, area.Dx(), area.Dy()))
		draw.Draw(canvas, canvas.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
		draw.Draw(canvas, canvas.Bounds(), layers[i], area.Min, draw.Over)
		frames[i] = peFrame{rect: canvas.Bounds(), img: canvas}
		delays[i] = max(10, an.Frames[i].Duration)
	}
	return frames, delays, nil
}

func encodeGanGIF(frames []peFrame, delays []int, loop bool) ([]byte, error) {
	g := &gif.GIF{LoopCount: 0}
	if !loop {
		g.LoopCount = -1
	}
	for i, f := range frames {
		if f.img == nil {
			return nil, fmt.Errorf("empty frame")
		}
		g.Image = append(g.Image, quantizeGIF(f.img))
		g.Delay = append(g.Delay, max(2, delays[i]/10))
		g.Disposal = append(g.Disposal, gif.DisposalBackground)
	}
	var out bytes.Buffer
	if err := gif.EncodeAll(&out, g); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

type ganiClip struct {
	path string
	at   int
}

// ganiSoundClips lists the sound files of an animation that can be found, with their start times.
func ganiSoundClips(an *gani.Animation, dir string) (clips []ganiClip) {
	at, found := 0, map[string]string{}
	for _, frame := range an.Frames {
		for _, sound := range frame.Sounds {
			file, seen := found[sound.FileName]
			if !seen {
				if data, err := assets.Read("sounds/" + sound.FileName); err == nil {
					file = filepath.Join(dir, fmt.Sprintf("sound%d%s", len(found), filepath.Ext(sound.FileName)))
					if os.WriteFile(file, data, 0o644) != nil {
						file = ""
					}
				} else {
					file, _ = assets.FindWorkspaceFile(sound.FileName)
				}
				found[sound.FileName] = file
			}
			if file != "" {
				clips = append(clips, ganiClip{file, at})
			}
		}
		at += frame.Duration
	}
	return clips
}

func encodeGanWebM(frames []peFrame, delays []int) ([]byte, error) {
	return encodeVideoFFmpeg(frames, delays, "webm", nil)
}

func encodeGanMP4(an *gani.Animation, frames []peFrame, delays []int) ([]byte, error) {
	var clips []ganiClip
	if cache, err := os.UserCacheDir(); err == nil && os.MkdirAll(filepath.Join(cache, "gsuite2"), 0o755) == nil {
		if dir, err := os.MkdirTemp(filepath.Join(cache, "gsuite2"), "sounds-*"); err == nil {
			defer os.RemoveAll(dir)
			clips = ganiSoundClips(an, dir)
		}
	}
	return encodeVideoFFmpeg(frames, delays, "mp4", clips)
}

func encodeVideoFFmpeg(frames []peFrame, delays []int, format string, clips []ganiClip) ([]byte, error) {
	if runtime.GOOS == "js" {
		return nil, fmt.Errorf("video export requires the native build")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, fmt.Errorf("video export requires ffmpeg on PATH")
	}
	var input, out, problems bytes.Buffer
	for i, f := range frames {
		if f.img == nil {
			return nil, fmt.Errorf("empty frame")
		}
		var still bytes.Buffer
		if err := png.Encode(&still, f.img); err != nil {
			return nil, err
		}
		for range max(1, (delays[i]+25)/50) {
			input.Write(still.Bytes())
		}
	}
	args := []string{"-y", "-loglevel", "error", "-f", "image2pipe", "-framerate", "20", "-i", "pipe:0"}
	filter, mix := "", ""
	for i, clip := range clips {
		args = append(args, "-i", clip.path)
		filter += fmt.Sprintf("[%d:a]adelay=%d:all=1[a%d];", i+1, clip.at, i)
		mix += fmt.Sprintf("[a%d]", i)
	}
	if len(clips) > 0 {
		args = append(args, "-filter_complex", fmt.Sprintf("%s%samix=inputs=%d:normalize=0[a]", filter, mix, len(clips)), "-map", "0:v", "-map", "[a]", "-c:a", "aac")
	}
	args = append(args, "-vf", "pad=ceil(iw/2)*2:ceil(ih/2)*2")
	if format == "mp4" {
		args = append(args, "-c:v", "libx264", "-pix_fmt", "yuv420p", "-movflags", "frag_keyframe+empty_moov", "-f", "mp4", "pipe:1")
	} else {
		args = append(args, "-c:v", "libvpx-vp9", "-pix_fmt", "yuva420p", "-f", "webm", "pipe:1")
	}
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &input, &out, &problems
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg: %s", firstNonEmpty(strings.TrimSpace(problems.String()), err.Error()))
	}
	return out.Bytes(), nil
}
