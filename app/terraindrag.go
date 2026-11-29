package app

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/io/pointer"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type terrainDrag struct {
	ed          *level.Editor
	x, y        int
	startY      int
	startHeight float64
	floored     bool
}

// terrainControlAt finds the height control point under a canvas position on the raised surface.
func terrainControlAt(ed *level.Editor, at image.Point) (int, int, bool) {
	g := ed.Terrain()
	if g == nil {
		return 0, 0, false
	}
	z := float64(max(1, ed.Zoom))
	worldX, projected := float64(at.X-ed.PanX)/z/16, float64(at.Y-ed.PanY)/z/16
	maxX, maxY := g.Width*64, g.Height*64
	worldY := projected
	for row := range maxY {
		top := float64(row) - math.Max(0, g.MemberHeight(0, 0, int(worldX*16), row*16))
		bottom := float64(row+1) - math.Max(0, g.MemberHeight(0, 0, int(worldX*16), (row+1)*16))
		if projected <= bottom && top < projected {
			if worldY = float64(row); math.Abs(bottom-top) >= 0.0001 {
				worldY += (projected - top) / (bottom - top)
			}
			break
		}
	}
	x, y := int(math.Floor(worldX+0.5001)), int(math.Floor(worldY+0.5001))
	return x, y, x >= 0 && y >= 0 && x <= maxX && y <= maxY && x%8 == 0 && y%8 == 0
}

// terrainInput drags a height control point; the right button snaps it to whole heights.
func (a *App) terrainInput(ed *level.Editor, info ui.ClickInfo) {
	g := ed.Terrain()
	right := info.Button == pointer.ButtonSecondary
	if (info.Started || info.PanStarted && right) && g != nil {
		if x, y, ok := terrainControlAt(ed, info.Position); ok {
			ed.Snapshot()
			a.terrain = terrainDrag{ed: ed, x: x, y: y, startY: info.Position.Y, startHeight: ed.GMap.Sample(x, y), floored: right}
		}
	}
	d := a.terrain
	if d.ed != ed || g == nil {
		return
	}
	if info.Dragging || info.Panning || info.Released || info.PanReleased {
		height := d.startHeight + float64(d.startY-info.Position.Y)/float64(16*max(1, ed.Zoom))
		if d.floored {
			height = math.Floor(height + 0.0001)
		}
		if info.Position.Y != d.startY && ed.GMap.SetHeightSpot(d.x, d.y, height) {
			ed.Dirty = true
			ed.Touch()
			a.status = "Terrain " + strconv.Itoa(d.x) + "," + strconv.Itoa(d.y) + " = " + strconv.FormatFloat(height, 'f', 2, 64)
		}
	}
	if info.Released || info.PanReleased {
		a.terrain = terrainDrag{}
	}
}

func (a *App) drawTerrainControls(c *ui.Context, canvas image.Rectangle, ed *level.Editor) {
	g := ed.Terrain()
	if g == nil || ed.Tool != level.ToolTerrain {
		return
	}
	defer clip.Rect(canvas).Push(c.Ops()).Pop()
	z := max(1, ed.Zoom)
	radius := c.Gtx.Metric.Dp(unit.Dp(4))
	yellow := color.NRGBA{R: 0xff, G: 0xd4, A: 0xff}
	for x := 0; x <= g.Width*64; x += 8 {
		px := canvas.Min.X + ed.PanX + x*16*z
		if px < canvas.Min.X-32*z || px > canvas.Max.X+32*z {
			continue
		}
		for y := 0; y <= g.Height*64; y += 8 {
			height := g.Sample(x, y)
			py := canvas.Min.Y + ed.PanY + int(math.Round((float64(y)-math.Max(0, height))*float64(16*z)))
			if py < canvas.Min.Y-32*z || py > canvas.Max.Y+32*z {
				continue
			}
			fill := yellow
			if a.terrain.ed == ed && a.terrain.x == x && a.terrain.y == y {
				fill = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
			}
			dot := image.Rect(px-radius, py-radius, px+radius, py+radius)
			paint.FillShape(c.Ops(), color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}, clip.Ellipse(dot).Op(c.Ops()))
			paint.FillShape(c.Ops(), fill, clip.Ellipse(dot.Inset(1)).Op(c.Ops()))
			c.TextFont(image.Rect(px-40, py-radius-14, px+40, py-radius-1), strconv.FormatFloat(height, 'f', 2, 64), 10, "monospace", yellow, ui.AlignCenter)
		}
	}
}
