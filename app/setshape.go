package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type ssTileType struct {
	ID    int
	Color color.NRGBA
	Desc  string
}

var ssTileTypes = []ssTileType{
	{0, color.NRGBA{0, 0, 0, 255}, ""},
	{1, color.NRGBA{0, 0, 0, 255}, ""},
	{2, color.NRGBA{194, 35, 35, 255}, "Hurt"},
	{3, color.NRGBA{156, 107, 66, 255}, "Chair"},
	{4, color.NRGBA{189, 189, 255, 255}, "Bed Upper"},
	{5, color.NRGBA{223, 223, 255, 255}, "Bed Lower"},
	{6, color.NRGBA{41, 123, 57, 255}, "Swamp"},
	{7, color.NRGBA{99, 0, 0, 255}, "Lava Swamp"},
	{8, color.NRGBA{90, 132, 198, 255}, "Shallow Water"},
	{9, color.NRGBA{0, 0, 0, 255}, ""},
	{10, color.NRGBA{0, 0, 0, 255}, ""},
	{11, color.NRGBA{57, 99, 165, 255}, "Water"},
	{12, color.NRGBA{255, 0, 0, 255}, "Lava"},
	{13, color.NRGBA{0, 0, 0, 255}, ""},
	{14, color.NRGBA{0, 0, 0, 255}, ""},
	{15, color.NRGBA{0, 0, 0, 255}, ""},
	{16, color.NRGBA{0, 0, 0, 255}, ""},
	{17, color.NRGBA{0, 0, 0, 255}, ""},
	{18, color.NRGBA{0, 0, 0, 255}, ""},
	{19, color.NRGBA{0, 0, 0, 255}, ""},
	{20, color.NRGBA{99, 82, 49, 255}, "Throw-through"},
	{21, color.NRGBA{123, 189, 148, 255}, "Jumping"},
	{22, color.NRGBA{128, 0, 128, 255}, "Blocking"},
}

func ssTileColor(id int) color.NRGBA {
	if id >= 0 && id < len(ssTileTypes) {
		return ssTileTypes[id].Color
	}
	return color.NRGBA{0, 0, 0, 255}
}

func (a *App) drawSetshape(c *ui.Context, r image.Rectangle) {
	s := &a.tool.setshape
	if s.W == 0 {
		s.W, s.H = 64, 64
		s.Tiles = make([]int, s.W*s.H)
		s.Selected = 22
		s.Zoom = 1
		s.Pencil = true
		s.ShowGrid = true
		s.Indent = 1
	}
	seedSetshapeHistory(s)
	ui.Fill(c.Ops(), r, c.Th.WindowBg)
	box := r
	ui.MarkRect("setshape.box", box)
	ui.Fill(c.Ops(), box, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 255})
	border := color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255}
	ui.Fill(c.Ops(), image.Rect(box.Min.X, box.Min.Y, box.Max.X, box.Min.Y+1), border)
	ui.Fill(c.Ops(), image.Rect(box.Min.X, box.Min.Y, box.Min.X+1, box.Max.Y), border)
	ui.Fill(c.Ops(), image.Rect(box.Max.X-1, box.Min.Y, box.Max.X, box.Max.Y), border)
	ui.Fill(c.Ops(), image.Rect(box.Min.X, box.Max.Y-1, box.Max.X, box.Max.Y), border)
	title := image.Rect(box.Min.X+1, box.Min.Y+1, box.Max.X-1, box.Min.Y+1+c.Gtx.Metric.Dp(unit.Dp(34)))
	ui.Fill(c.Ops(), title, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 255})
	ui.Fill(c.Ops(), image.Rect(title.Min.X, title.Max.Y-1, title.Max.X, title.Max.Y), color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 255})
	x := title.Min.X + 8
	bh := c.Gtx.Metric.Dp(unit.Dp(22))
	by := title.Min.Y + 5
	chromeAt := func(id, label string, br image.Rectangle, active bool) bool {
		ui.MarkRect(id, br)
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		fill := color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255}
		if active {
			fill = color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 0xff}
		} else if info.Hover {
			fill = color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255}
		}
		ui.Fill(c.Ops(), br, fill)
		ui.Stroke(c.Ops(), br, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 255})
		ui.Fill(c.Ops(), image.Rect(br.Min.X+1, br.Min.Y+1, br.Max.X-1, br.Min.Y+2), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255})
		ui.Fill(c.Ops(), image.Rect(br.Min.X+1, br.Min.Y+1, br.Min.X+2, br.Max.Y-1), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255})
		if label != "" {
			c.TextMid(br, label, 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 255}, ui.AlignCenter)
		}
		reg()
		return info.Clicked
	}
	chromeBtn := func(id, label string, width int, active bool) bool {
		br := image.Rect(x, by, x+width, by+bh)
		ok := chromeAt(id, label, br, active)
		x = br.Max.X + 6
		return ok
	}
	textW := func(label string) int {
		return c.Fonts.Measure(c.Gtx, label, 12, "chevyray", 1<<20, ui.AlignStart).X
	}
	if chromeBtn("ssGenerate", "Generate", 79, false) {
		if s.CutMode {
			if s.SelActive {
				s.SetimgText = setimgpartLine(s)
				s.ShowSetimg = true
			}
		} else {
			s.Output = setshapeOutput(s)
			s.ShowOutput = true
		}
	}
	if chromeBtn("ssClear", "Clear", 58, false) {
		pushSetshapeHistory(s)
		for i := range s.Tiles {
			s.Tiles[i] = 0
		}
	}
	if chromeBtn("ssImport", "Import", 63, false) {
		s.ShowImport = true
		s.ImportText.SetText("")
		s.ImportInit = true
	}
	if chromeBtn("ssLoadImage", "Load Image", 91, false) {
		if a.explorer != nil && runtime.GOOS != "js" {
			a.chooseSetshapeImage()
		} else if img, err := assets.Image("images/pics1.png"); err == nil {
			s.Background = img
			s.BGName = "pics1.png"
			ensureGridFitsImage(s)
		}
	}
	cutLabel := "Setimgpart"
	cutWidth := 90
	if s.CutMode {
		cutLabel = "Setshape2"
		cutWidth = 88
	}
	if chromeBtn("ssCut", cutLabel, cutWidth, s.CutMode) {
		s.CutMode = !s.CutMode
	}
	if s.CutMode {
		sr := image.Rect(x, by-2, x+75, by-2+26)
		if chromeAt("ssSnap", "Snap", sr, s.Snap) {
			s.Snap = !s.Snap
		}
		x = sr.Max.X + 6
	}
	x += 2
	ui.Fill(c.Ops(), image.Rect(x, by+1, x+1, by+bh-1), color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
	x += 9
	if !s.CutMode {
		pr := image.Rect(x, by-1, x+textW("\u270e")+26, by-1+25)
		if chromeAt("ssPencil", "\u270e", pr, s.Pencil) {
			s.Pencil = true
		}
		x = pr.Max.X + 6
		er := image.Rect(x, by-2, x+42, by-2+26)
		ui.MarkRect("ssEraser", er)
		info, reg := a.area("ssEraser").Update(c.Gtx, er, pointer.CursorPointer)
		fill := color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255}
		if !s.Pencil {
			fill = color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 0xff}
		} else if info.Hover {
			fill = color.NRGBA{R: 0x4a, G: 0x4a, B: 0x4a, A: 255}
		}
		ui.Fill(c.Ops(), er, fill)
		ui.Stroke(c.Ops(), er, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 255})
		ui.Fill(c.Ops(), image.Rect(er.Min.X+1, er.Min.Y+1, er.Max.X-1, er.Min.Y+2), color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
		ui.DrawIcon(c.Ops(), a.icon("eraser", iconWhite), image.Rect(er.Min.X+15, er.Min.Y+7, er.Min.X+27, er.Min.Y+19))
		reg()
		if info.Clicked {
			s.Pencil = false
		}
		x = er.Max.X + 6
	}
	body := image.Rect(box.Min.X+1, title.Max.Y, box.Max.X-1, box.Max.Y-1)
	picker := image.Rect(body.Min.X, body.Min.Y, body.Min.X+36, body.Max.Y)
	canvas := body
	if !s.CutMode {
		ui.Fill(c.Ops(), picker, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 255})
		vis := 0
		for _, t := range ssTileTypes {
			if t.Desc == "" {
				continue
			}
			sw := image.Rect(picker.Min.X+3, picker.Min.Y+3+vis*30, picker.Min.X+31, picker.Min.Y+31+vis*30)
			ui.MarkRect(fmt.Sprintf("setshape.swatch:%d", t.ID), sw)
			info, reg := a.area(fmt.Sprintf("sstile:%d", t.ID)).Update(c.Gtx, sw, pointer.CursorPointer)
			ui.Fill(c.Ops(), sw, t.Color)
			ui.Stroke(c.Ops(), sw, 1, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
			if t.ID == s.Selected {
				ui.Stroke(c.Ops(), sw.Inset(-2), 2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			} else if info.Hover {
				ui.Stroke(c.Ops(), sw, 1, c.Th.BorderHover)
			}
			c.TextMid(sw, strconv.Itoa(t.ID), 11, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, ui.AlignCenter)
			if info.Clicked {
				s.Selected = t.ID
			}
			reg()
			vis++
		}
		canvas.Min.X = picker.Max.X
	}
	ui.MarkRect("setshape.picker", picker)
	ui.MarkRect("setshape.canvas", canvas)
	ui.Fill(c.Ops(), canvas, color.NRGBA{R: 0x32, G: 0x32, B: 0x32, A: 255})
	zoom := s.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	cell := max(1, int(math.Round(16*zoom)))
	gridW, gridH := cell*s.W, cell*s.H
	ox := canvas.Min.X + s.PanX
	oy := canvas.Min.Y + s.PanY
	grid := image.Rect(ox, oy, ox+gridW, oy+gridH)
	ui.MarkRect("setshape.grid", grid)
	ui.WithClip(c.Ops(), canvas, func() {
		if s.Background != nil {
			b := s.Background.Bounds()
			dest := image.Rect(ox, oy, ox+int(float64(b.Dx())*zoom), oy+int(float64(b.Dy())*zoom))
			ui.WithOpacity(c.Ops(), 0.9, func() { ui.DrawImage(c.Ops(), s.Background, dest, false) })
		}
		info, reg := s.Area.Update(c.Gtx, canvas, pointer.CursorCrosshair)
		if info.Scroll.Y != 0 && info.Hover {
			oldZoom := zoom
			step := 0.9
			if info.Scroll.Y < 0 {
				step = 1.1
			}
			zoom = math.Max(0.25, math.Min(32, zoom*step))
			if zoom != oldZoom {
				zr := zoom / oldZoom
				mx, my := info.Position.X, info.Position.Y
				s.PanX = mx - int(math.Round(float64(mx-s.PanX)*zr))
				s.PanY = my - int(math.Round(float64(my-s.PanY)*zr))
				s.Zoom = zoom
				cell = max(1, int(math.Round(16*zoom)))
			}
		}
		if info.Panning && (!s.CutMode || info.Button == pointer.ButtonTertiary) {
			s.PanX += info.DragDelta.X
			s.PanY += info.DragDelta.Y
			ox += info.DragDelta.X
			oy += info.DragDelta.Y
		}
		gx := info.Position.X - s.PanX
		gy := info.Position.Y - s.PanY
		px, py := gx/max(1, cell), gy/max(1, cell)
		if info.Started && info.Button == pointer.ButtonPrimary && !s.CutMode {
			pushSetshapeHistory(s)
		}
		if (info.Pressed || info.Dragging || info.Clicked) && info.Button == pointer.ButtonPrimary && !s.CutMode {
			if gx >= 0 && gy >= 0 && px < s.W && py < s.H {
				if s.Pencil {
					s.Tiles[py*s.W+px] = s.Selected
				} else {
					s.Tiles[py*s.W+px] = 0
				}
			}
		}
		if s.CutMode {
			wx := float64(info.Position.X-s.PanX) / zoom
			wy := float64(info.Position.Y-s.PanY) / zoom
			snapStep := 16.0
			if zoom >= 10 {
				snapStep = 1
			} else if zoom >= 4 {
				snapStep = 4
			}
			snap := func(v float64) float64 { return math.Floor(v/snapStep) * snapStep }
			secondary := info.Button == pointer.ButtonSecondary
			shouldSnap := s.Snap || info.Shift || secondary
			startSel := (info.Started && info.Button == pointer.ButtonPrimary) || (info.PanStarted && secondary)
			dragSel := (info.Dragging && info.Button == pointer.ButtonPrimary) || (info.Panning && secondary)
			endSel := info.Released || info.PanReleased
			if startSel {
				if shouldSnap {
					wx, wy = snap(wx), snap(wy)
				}
				s.SelMode = 1
				s.SelDX, s.SelDY = wx, wy
				s.SelEX, s.SelEY = wx, wy
				if s.SelActive {
					if h := ssSelHandleAt(s, wx, wy, zoom); h != 0 {
						s.SelMode = 3
						s.SelHandle = h
						s.SelStartX, s.SelStartY = s.SelX, s.SelY
						s.SelStartW, s.SelStartH = s.SelW, s.SelH
					} else if ssPointInSel(s, wx, wy) {
						s.SelMode = 2
						s.SelStartX, s.SelStartY = s.SelX, s.SelY
					}
				}
				if s.SelMode == 1 {
					s.SelActive = false
				}
			}
			if dragSel && s.SelMode != 0 {
				if shouldSnap {
					wx, wy = snap(wx), snap(wy)
				}
				switch s.SelMode {
				case 1:
					s.SelEX, s.SelEY = wx, wy
				case 2:
					s.SelX = s.SelStartX + (wx - s.SelDX)
					s.SelY = s.SelStartY + (wy - s.SelDY)
				case 3:
					x1, y1 := s.SelStartX, s.SelStartY
					x2, y2 := x1+s.SelStartW, y1+s.SelStartH
					if s.SelHandle&1 != 0 {
						x1 = wx
					}
					if s.SelHandle&2 != 0 {
						x2 = wx
					}
					if s.SelHandle&4 != 0 {
						y1 = wy
					}
					if s.SelHandle&8 != 0 {
						y2 = wy
					}
					s.SelX, s.SelY = math.Min(x1, x2), math.Min(y1, y2)
					s.SelW, s.SelH = math.Max(1, math.Abs(x2-x1)), math.Max(1, math.Abs(y2-y1))
				}
			}
			if endSel && s.SelMode == 1 {
				sx, sy := math.Min(s.SelDX, s.SelEX), math.Min(s.SelDY, s.SelEY)
				sw, sh := math.Abs(s.SelEX-s.SelDX), math.Abs(s.SelEY-s.SelDY)
				if sw > 0 && sh > 0 {
					s.SelX, s.SelY, s.SelW, s.SelH = sx, sy, sw, sh
					s.SelActive = true
				} else {
					s.SelActive = false
				}
			}
			if endSel && s.SelMode == 3 {
				s.SelActive = true
			}
			if endSel {
				s.SelMode = 0
			}
		}
		reg()
		for y := 0; y < s.H; y++ {
			for x := 0; x < s.W; x++ {
				id := s.Tiles[y*s.W+x]
				if id == 0 {
					continue
				}
				cr := image.Rect(ox+x*cell, oy+y*cell, ox+(x+1)*cell, oy+(y+1)*cell)
				col := ssTileColor(id)
				ui.Fill(c.Ops(), cr, col)
				dark := color.NRGBA{R: uint8(max(0, int(col.R)-50)), G: uint8(max(0, int(col.G)-50)), B: uint8(max(0, int(col.B)-50)), A: 255}
				ui.Stroke(c.Ops(), cr, max(1, int(math.Round(zoom))), dark)
			}
		}
		gridCol := mixToward(color.NRGBA{R: 0x32, G: 0x32, B: 0x32, A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 0.28)
		if s.CutMode {
			maxX, maxY := s.W*16, s.H*16
			if zoom >= 10 {
				for i := 0; i <= maxX; i++ {
					gx := ox + int(math.Round(float64(i)*zoom))
					ui.Fill(c.Ops(), image.Rect(gx, oy, gx+1, oy+gridH), withAlphaCol(gridCol, 0.18))
				}
				for i := 0; i <= maxY; i++ {
					gy := oy + int(math.Round(float64(i)*zoom))
					ui.Fill(c.Ops(), image.Rect(ox, gy, ox+gridW, gy+1), withAlphaCol(gridCol, 0.18))
				}
			} else if zoom >= 4 {
				for i := 0; i <= maxX; i += 4 {
					gx := ox + int(math.Round(float64(i)*zoom))
					ui.Fill(c.Ops(), image.Rect(gx, oy, gx+1, oy+gridH), withAlphaCol(gridCol, 0.28))
				}
				for i := 0; i <= maxY; i += 4 {
					gy := oy + int(math.Round(float64(i)*zoom))
					ui.Fill(c.Ops(), image.Rect(ox, gy, ox+gridW, gy+1), withAlphaCol(gridCol, 0.28))
				}
			}
		}
		if s.ShowGrid && cell >= 6 {
			ui.Grid(c.Ops(), image.Rect(ox, oy, ox+gridW, oy+gridH), cell, gridCol)
			ui.Fill(c.Ops(), image.Rect(ox+gridW-1, oy, ox+gridW, oy+gridH), gridCol)
			ui.Fill(c.Ops(), image.Rect(ox, oy+gridH-1, ox+gridW, oy+gridH), gridCol)
		}
		if s.CutMode {
			if s.SelMode == 1 {
				sx, sy := math.Min(s.SelDX, s.SelEX), math.Min(s.SelDY, s.SelEY)
				sw, sh := math.Abs(s.SelEX-s.SelDX), math.Abs(s.SelEY-s.SelDY)
				sr := image.Rect(ox+int(math.Round(sx*zoom)), oy+int(math.Round(sy*zoom)), ox+int(math.Round((sx+sw)*zoom)), oy+int(math.Round((sy+sh)*zoom)))
				ui.Fill(c.Ops(), sr, color.NRGBA{R: 255, G: 255, A: 128})
				ui.Stroke(c.Ops(), sr, 1, color.NRGBA{R: 255, G: 255, A: 255})
				c.Text(image.Rect(sr.Min.X+5, sr.Min.Y-18, sr.Min.X+130, sr.Min.Y-2), fmt.Sprintf("%d x %d", int(math.Floor(sw)), int(math.Floor(sh))), 12, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, ui.AlignStart)
			}
			if s.SelActive {
				sr := image.Rect(ox+int(math.Round(s.SelX*zoom)), oy+int(math.Round(s.SelY*zoom)), ox+int(math.Round((s.SelX+s.SelW)*zoom)), oy+int(math.Round((s.SelY+s.SelH)*zoom)))
				ui.Fill(c.Ops(), sr, color.NRGBA{R: 255, G: 255, A: 56})
				ui.Stroke(c.Ops(), sr, 1, color.NRGBA{R: 255, G: 255, A: 255})
				for _, h := range ssSelHandles(s) {
					hp := image.Pt(ox+int(math.Round(h[0]*zoom)), oy+int(math.Round(h[1]*zoom)))
					hr := image.Rect(hp.X-4, hp.Y-4, hp.X+4, hp.Y+4)
					ui.Fill(c.Ops(), hr, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
					ui.Stroke(c.Ops(), hr, 1, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 255})
				}
			}
		}
	})
	c.TextFont(image.Rect(canvas.Min.X+8, canvas.Max.Y-26, canvas.Max.X, canvas.Max.Y-8), fmt.Sprintf("Zoom: %d%%", int(math.Round(zoom*100))), 12, "chevyray", color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 255}, ui.AlignStart)
	a.drawSetshapeModals(c, s, r)
}

func mixToward(a, b color.NRGBA, t float64) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 255}
}

func withAlphaCol(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(math.Round(float64(c.A) * a))
	return c
}

func ssPointInSel(s *setshapeTool, wx, wy float64) bool {
	return s.SelActive && wx >= s.SelX && wx <= s.SelX+s.SelW && wy >= s.SelY && wy <= s.SelY+s.SelH
}

func ssSelHandles(s *setshapeTool) [8][2]float64 {
	x1, y1 := s.SelX, s.SelY
	x2, y2 := s.SelX+s.SelW, s.SelY+s.SelH
	mx, my := (x1+x2)/2, (y1+y2)/2
	return [8][2]float64{{x1, y1}, {x2, y1}, {x1, y2}, {x2, y2}, {mx, y1}, {mx, y2}, {x1, my}, {x2, my}}
}

func ssSelHandleAt(s *setshapeTool, wx, wy, zoom float64) int {
	half := 4 / zoom
	bits := [8]int{5, 6, 9, 10, 4, 8, 1, 2}
	for i, h := range ssSelHandles(s) {
		if math.Abs(wx-h[0]) <= half && math.Abs(wy-h[1]) <= half {
			return bits[i]
		}
	}
	return 0
}

func setimgpartLine(s *setshapeTool) string {
	name := "imagename.png"
	if s.BGName != "" {
		name = s.BGName
	}
	return fmt.Sprintf("setimgpart(%s, %d, %d, %d, %d);", name, int(math.Floor(s.SelX)), int(math.Floor(s.SelY)), int(math.Floor(s.SelW)), int(math.Floor(s.SelH)))
}

func appendSetimgpart(s *setshapeTool, comment string) {
	if !s.SelActive {
		return
	}
	line := setimgpartLine(s)
	comment = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(comment, "\r", " "), "\n", " "))
	if comment != "" {
		line += " // " + comment
	}
	if s.SetimgText != "" {
		s.SetimgText += "\n"
	}
	s.SetimgText += line
	s.ShowSetimg = true
}

func ensureGridFitsImage(s *setshapeTool) {
	if s.Background == nil {
		return
	}
	b := s.Background.Bounds()
	w := max(64, (b.Dx()+15)/16)
	h := max(64, (b.Dy()+15)/16)
	if w == s.W && h == s.H {
		return
	}
	next := make([]int, w*h)
	copyW, copyH := min(s.W, w), min(s.H, h)
	for y := 0; y < copyH; y++ {
		for x := 0; x < copyW; x++ {
			next[x+y*w] = s.Tiles[x+y*s.W]
		}
	}
	s.W, s.H, s.Tiles = w, h, next
}

// chooseSetshapeImage opens the native image picker and applies the decoded image.
func (a *App) chooseSetshapeImage() {
	ex := a.explorer
	go func() {
		rc, err := chooseFile(ex, ".png", ".gif", ".jpg", ".jpeg", ".mng", ".webp", ".bmp")
		if err != nil || rc == nil {
			return
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return
		}
		name := "imagename.png"
		switch f := rc.(type) {
		case *os.File:
			name = filepath.Base(f.Name())
		case interface{ URI() string }:
			if u := f.URI(); u != "" {
				name = filepath.Base(u)
			}
		}
		a.queueUI(func() {
			a.tool.setshape.importBackground(img, name)
			if a.win != nil {
				a.win.Invalidate()
			}
		})
	}()
}

func (a *App) HandleDroppedPath(path string) {
	a.queueUI(func() { a.handleDroppedPathNow(path) })
}

func (a *App) handleDroppedPathNow(path string) {
	ext := strings.ToLower(filepath.Ext(path))
	if a.active >= 0 && a.active < len(a.docs) && a.docs[a.active].Kind == KindSetshape {
		switch ext {
		case ".png", ".gif", ".jpg", ".jpeg", ".mng", ".webp", ".bmp":
			a.importSetshapeImageFile(path)
			return
		}
	}
	if err := a.OpenPath(path); err != nil {
		a.status = err.Error()
	}
}

func (a *App) importSetshapeImageFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		a.status = err.Error()
		return
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		a.status = "Unsupported image: " + filepath.Base(path)
		return
	}
	a.tool.setshape.importBackground(img, filepath.Base(path))
	a.status = "Loaded " + filepath.Base(path)
	if a.win != nil {
		a.win.Invalidate()
	}
}

// importBackground shows a user image and releases the one it replaces.
func (s *setshapeTool) importBackground(img image.Image, name string) {
	if s.imported != nil {
		ui.Forget(s.imported)
	}
	assets.Retain(img)
	s.imported, s.Background, s.BGName = img, img, name
	ensureGridFitsImage(s)
}

func seedSetshapeHistory(s *setshapeTool) {
	if s.HistoryInit {
		return
	}
	s.History = []setshapeHist{{W: s.W, H: s.H, Tiles: append([]int(nil), s.Tiles...)}}
	s.HistoryIdx = 0
	s.HistoryInit = true
}

func pushSetshapeHistory(s *setshapeTool) {
	seedSetshapeHistory(s)
	s.History = s.History[:s.HistoryIdx+1]
	s.History = append(s.History, setshapeHist{W: s.W, H: s.H, Tiles: append([]int(nil), s.Tiles...)})
	s.HistoryIdx = len(s.History) - 1
	if len(s.History) > 50 {
		s.History = s.History[1:]
		s.HistoryIdx--
	}
}

func applySetshapeHist(s *setshapeTool, h setshapeHist) {
	s.W, s.H = h.W, h.H
	s.Tiles = append([]int(nil), h.Tiles...)
}

func (a *App) undoSetshape() {
	s := &a.tool.setshape
	if !s.HistoryInit || s.HistoryIdx <= 0 {
		return
	}
	s.HistoryIdx--
	applySetshapeHist(s, s.History[s.HistoryIdx])
}

func (a *App) redoSetshape() {
	s := &a.tool.setshape
	if !s.HistoryInit || s.HistoryIdx >= len(s.History)-1 {
		return
	}
	s.HistoryIdx++
	applySetshapeHist(s, s.History[s.HistoryIdx])
}

func lenVisibleBefore(id int) int {
	n := 0
	for _, t := range ssTileTypes {
		if t.Desc == "" {
			continue
		}
		if t.ID == id {
			return n
		}
		n++
	}
	return n
}

func setshapeOutput(s *setshapeTool) string {
	ind := strings.Repeat(" ", max(0, s.Indent)*2)
	var b strings.Builder
	if s.GS1 {
		fmt.Fprintf(&b, "%ssetshape2 %d,%d,{\n", ind, s.W, s.H)
	} else {
		fmt.Fprintf(&b, "%ssetshape2(%d,%d,{\n", ind, s.W, s.H)
	}
	for y := 0; y < s.H; y++ {
		b.WriteString(ind + "  ")
		for x := 0; x < s.W; x++ {
			v := s.Tiles[y*s.W+x]
			fmt.Fprintf(&b, "%d%s,", v, map[bool]string{true: " ", false: ""}[v < 10])
		}
		b.WriteByte('\n')
	}
	if s.GS1 {
		b.WriteString(ind + "};")
	} else {
		b.WriteString(ind + "});")
	}
	return b.String()
}

func (a *App) drawSetshapeModals(c *ui.Context, s *setshapeTool, window image.Rectangle) {
	window = image.Rect(0, 0, c.Gtx.Constraints.Max.X, c.Gtx.Constraints.Max.Y)
	if !s.ShowOutput && !s.ShowImport && !s.ShowSetimg && !s.ShowSetimgName {
		return
	}
	btn := func(id string, r image.Rectangle, label string) bool {
		ui.MarkRect(id, r)
		info, reg := a.area(id).Update(c.Gtx, r, pointer.CursorPointer)
		fill := color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255}
		if info.Hover {
			fill = color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255}
		}
		ui.Fill(c.Ops(), r, fill)
		ui.Stroke(c.Ops(), r, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 255})
		ui.Fill(c.Ops(), image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X-1, r.Min.Y+2), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255})
		ui.Fill(c.Ops(), image.Rect(r.Min.X+1, r.Min.Y+1, r.Min.X+2, r.Max.Y-1), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255})
		c.TextMid(r, label, 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignCenter)
		reg()
		return info.Clicked
	}
	frame := func(r image.Rectangle, title string) {
		ui.Fill(c.Ops(), r, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 255})
		ui.Stroke(c.Ops(), r, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255})
		t := image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X-1, r.Min.Y+35)
		ui.Fill(c.Ops(), t, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 255})
		c.TextMid(image.Rect(t.Min.X+12, t.Min.Y, t.Max.X-12, t.Max.Y), title, 12, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 255}, ui.AlignStart)
	}
	codeBox := func(r image.Rectangle, text string) {
		ui.Fill(c.Ops(), r, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255})
		ui.Stroke(c.Ops(), r, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255})
		inner := image.Rect(r.Min.X+8, r.Min.Y+8, r.Max.X-8, r.Max.Y-8)
		if inner.Empty() {
			return
		}
		defer clip.Rect(inner).Push(c.Ops()).Pop()
		c.TextFont(inner, text, 12, "chevyray", color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 255}, ui.AlignStart)
	}
	footer := func(r image.Rectangle) image.Rectangle {
		f := image.Rect(r.Min.X+1, r.Max.Y-40, r.Max.X-1, r.Max.Y-1)
		ui.Fill(c.Ops(), image.Rect(f.Min.X, f.Min.Y, f.Max.X, f.Min.Y+1), color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 255})
		return f
	}
	footerBtn := func(id string, f image.Rectangle, right int, width int, label string) bool {
		return btn(id, image.Rect(f.Max.X-right-width, f.Min.Y+9, f.Max.X-right, f.Min.Y+9+22), label)
	}
	copyText := func(text string) {
		if text != "" {
			c.Gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
		}
	}
	if s.ShowOutput {
		a.modalBlockOnly(c, window)
		r := centered(window, 700, 390)
		ui.MarkRect("ssOutputDialog", r)
		frame(r, "Setshape2 Output")
		ed := image.Rect(r.Min.X+15, r.Min.Y+49, r.Max.X-15, r.Min.Y+309)
		ui.MarkRect("ssOutputEditor", ed)
		codeBox(ed, s.Output)
		rowY := ed.Max.Y + 10
		c.TextMid(image.Rect(r.Min.X+15, rowY, r.Min.X+58, rowY+18), "Indent:", 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 255}, ui.AlignStart)
		sl := image.Rect(r.Min.X+58, rowY+4, r.Min.X+148, rowY+12)
		old := s.Indent
		val := c.SliderTall(&s.IndentSlider, sl, float64(s.Indent), 0, 20)
		s.Indent = clamp(int(val+0.5), 0, 20)
		if s.Indent != old {
			s.Output = setshapeOutput(s)
		}
		c.TextMid(image.Rect(r.Min.X+152, rowY, r.Min.X+180, rowY+18), strconv.Itoa(s.Indent), 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 255}, ui.AlignStart)
		box := image.Rect(r.Min.X+165, rowY-2, r.Min.X+178, rowY+11)
		ui.Fill(c.Ops(), box, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255})
		ui.Stroke(c.Ops(), box, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
		if s.GS1 {
			ui.CheckMark(c.Ops(), box, iconWhite)
		}
		if info, reg := a.area("ssOutGS1").Update(c.Gtx, image.Rect(box.Min.X, rowY-2, r.Min.X+230, rowY+16), pointer.CursorPointer); info.Clicked {
			s.GS1 = !s.GS1
			s.Output = setshapeOutput(s)
			reg()
		} else {
			reg()
		}
		c.TextMid(image.Rect(box.Max.X+6, rowY, r.Min.X+250, rowY+18), "GS1", 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 255}, ui.AlignStart)
		f := footer(r)
		if footerBtn("ssOutCopy", f, 12+58+8, 55, "Copy") {
			copyText(s.Output)
		}
		if footerBtn("ssOutClose", f, 12, 58, "Close") {
			s.ShowOutput = false
		}
	}
	if s.ShowImport {
		a.modalBackdrop(c, window)
		r := centered(window, 500, 369)
		ui.MarkRect("ssImportDialog", r)
		frame(r, "Import Setshape2")
		ar := image.Rect(r.Min.X+15, r.Min.Y+49, r.Max.X-15, r.Min.Y+309)
		ui.MarkRect("ssImportEditor", ar)
		ui.Fill(c.Ops(), ar, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255})
		ui.Stroke(c.Ops(), ar, 1, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255})
		func() {
			inner := image.Rect(ar.Min.X+8, ar.Min.Y+8, ar.Max.X-8, ar.Max.Y-8)
			defer op.Offset(inner.Min).Push(c.Ops()).Pop()
			defer clip.Rect(image.Rect(0, 0, inner.Dx(), inner.Dy())).Push(c.Ops()).Pop()
			sub := c.Gtx
			sub.Constraints = layout.Exact(inner.Size())
			s.ImportText.SingleLine = false
			s.ImportText.Layout(sub, c.Fonts.Shaper, c.Fonts.Face(c.Metrics.FontName), c.Metrics.BodySize, ui.ColorOp(c.Ops(), c.Th.Text), ui.ColorOp(c.Ops(), c.Th.SelectionBg))
			if s.ImportText.Text() == "" {
				c.Text(image.Rect(2, 2, inner.Dx()-2, 20), "Paste setshape2 code here (GS1 or GS2)...", 12, c.Th.Placeholder, ui.AlignStart)
			}
		}()
		f := footer(r)
		if footerBtn("ssImpOK", f, 12+63+8, 63, "Import") {
			a.importSetshape(s, s.ImportText.Text())
			s.ShowImport = false
		}
		if footerBtn("ssImpCancel", f, 12, 63, "Cancel") {
			s.ShowImport = false
		}
	}
	if s.ShowSetimgName {
		a.modalBlockOnly(c, window)
		r := centered(window, 320, 129)
		ui.MarkRect("ssNameDialog", r)
		frame(r, "Name Cut")
		ir := image.Rect(r.Min.X+15, r.Min.Y+49, r.Max.X-15, r.Min.Y+75)
		ui.Fill(c.Ops(), ir, color.NRGBA{R: 0x25, G: 0x25, B: 0x25, A: 255})
		ui.Stroke(c.Ops(), ir, 1, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255})
		c.Input(&s.SetimgNameInput, image.Rect(ir.Min.X+7, ir.Min.Y+1, ir.Max.X-7, ir.Max.Y-1), "", "comment name")
		f := footer(r)
		if footerBtn("ssNameAdd", f, 12+58+8, 48, "Add") {
			appendSetimgpart(s, s.SetimgNameInput.Editor.Text())
			s.ShowSetimgName = false
		}
		if footerBtn("ssNameClose", f, 12, 58, "Close") {
			s.ShowSetimgName = false
		}
	}
	if s.ShowSetimg {
		a.modalBlockOnly(c, window)
		r := centered(window, 420, 363)
		ui.MarkRect("ssSetimgDialog", r)
		frame(r, "Setimgpart Output")
		line := s.SetimgText
		if line == "" {
			line = setimgpartLine(s)
		}
		ed := image.Rect(r.Min.X+15, r.Min.Y+49, r.Max.X-15, r.Min.Y+309)
		ui.MarkRect("ssSetimgEditor", ed)
		codeBox(ed, line)
		f := footer(r)
		if footerBtn("ssCutCopy", f, 12+58+8, 55, "Copy") {
			copyText(line)
		}
		if footerBtn("ssCutClose", f, 12, 58, "Close") {
			s.ShowSetimg = false
		}
	}
}

func (a *App) importSetshape(s *setshapeTool, text string) {
	open := strings.Index(text, "{")
	close := strings.LastIndex(text, "}")
	if open < 0 || close <= open {
		return
	}
	head := strings.TrimSpace(text[:open])
	head = strings.ReplaceAll(head, "setshape2", "")
	head = strings.Trim(head, "() ")
	parts := strings.FieldsFunc(head, func(r rune) bool { return r == ',' || r == ' ' })
	w, h := s.W, s.H
	if len(parts) >= 2 {
		w, _ = strconv.Atoi(parts[0])
		h, _ = strconv.Atoi(parts[1])
	}
	if w <= 0 {
		w = 64
	}
	if h <= 0 {
		h = 64
	}
	w = max(64, w)
	h = max(64, h)
	tiles := make([]int, w*h)
	vals := strings.FieldsFunc(text[open+1:close], func(r rune) bool { return r == ',' || r == '\n' || r == '\r' || r == ' ' || r == '\t' })
	for i := 0; i < len(vals) && i < len(tiles); i++ {
		v, _ := strconv.Atoi(strings.TrimSpace(vals[i]))
		tiles[i] = v
	}
	pushSetshapeHistory(s)
	s.W, s.H, s.Tiles = w, h, tiles
	s.PanX, s.PanY, s.Zoom = 0, 0, 1
}
