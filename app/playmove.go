package app

import (
	"math"

	"github.com/MorenoLand/GScript.Suite2/level"
)

// playSurface reports what the player stands on and how fast it lets them walk.
func (a *App) playSurface(ed *level.Editor) (sitting, swimming bool, speed float64) {
	tile := ed.TileTypeAt(a.playX, a.playY+7)
	if ed.Terrain() != nil {
		if ed.TerrainHeightAt(int(a.playX), int(a.playY+7)) < 0 {
			return false, true, 0.6
		}
		return false, false, 1
	}
	switch tile {
	case 3:
		return true, false, 0.3
	case 11:
		return false, true, 0.6
	}
	return false, false, 1
}

// playLift is how far the terrain raises the player's feet, in level pixels.
func (a *App) playLift(ed *level.Editor) float64 {
	if ed.Terrain() == nil {
		return 0
	}
	return ed.TerrainHeightAt(int(a.playX), int(a.playY+23)) * 16
}

func (a *App) canPlayMove(ed *level.Editor, x, y float64) bool {
	return (a.playNoclip || ed.CanStandAt(x, y+7)) && !a.blockedByObject(ed, x, y)
}

// cornerSlide nudges the player a pixel sideways when a corner blocks the step.
func (a *App) cornerSlide(ed *level.Editor, stepX, stepY float64, proactive bool, wantX, wantY float64) bool {
	sign := func(v float64) float64 {
		if v == 0 {
			return 0
		}
		return math.Copysign(1, v)
	}
	sideX, sideY := -sign(stepY), sign(stepX)
	length := math.Hypot(stepX, stepY)
	if length == 0 {
		return false
	}
	dirX, dirY := stepX/length, stepY/length
	if proactive && a.canPlayMove(ed, a.playX+dirX*9, a.playY+dirY*9) {
		return false
	}
	directions := []float64{-1, 1}
	if dot := wantX*sideX + wantY*sideY; dot != 0 {
		directions = []float64{sign(dot)}
	}
	ahead := math.Max(length, 1)
	for _, direction := range directions {
		for amount := 1.0; amount <= 3; amount++ {
			x, y := a.playX+sideX*direction*amount, a.playY+sideY*direction*amount
			if a.canPlayMove(ed, x, y) && a.canPlayMove(ed, x+dirX*ahead, y+dirY*ahead) {
				a.playX, a.playY = a.playX+sideX*direction, a.playY+sideY*direction
				return true
			}
		}
	}
	return false
}

// holdPlayGrab keeps a grab while its key is held and reports whether the player is pulling.
func (a *App) holdPlayGrab() bool {
	if a.playGrabbing && !a.keyGrab {
		a.playGrabbing = false
	}
	if !a.playGrabbing {
		return false
	}
	a.playDir = a.playGrabDir
	return []bool{a.keyDown, a.keyRight, a.keyUp, a.keyLeft}[a.playGrabDir]
}

// updatePush starts the push pose after a second of walking into something.
func (a *App) updatePush(blocked bool, dt float64) {
	switch {
	case a.playGrabbing:
		a.playPushTime, a.playPushHold, a.playPushing = 0, 0, false
	case blocked:
		a.playPushTime, a.playPushHold = a.playPushTime+dt, 0.15
		a.playPushing = a.playPushing || a.playPushTime > 1
	case a.playPushing:
		if a.playPushHold = math.Max(0, a.playPushHold-dt); a.playPushHold == 0 {
			a.playPushing, a.playPushTime = false, 0
		}
	default:
		a.playPushTime = 0
	}
}

func (a *App) selectPlayGani(ed *level.Editor, pulling bool) {
	sitting, swimming, _ := a.playSurface(ed)
	if a.playCarrying != "" && (sitting || swimming) {
		a.throwPlayObject()
	}
	if a.playAttackTimer > 0 || a.playFreezeTimer > 0 || a.playSignOpen {
		return
	}
	name := a.pGani(0, "idle.gani")
	switch {
	case a.playGrabbing && !pulling:
		name = a.pGani(5, "grab.gani")
	case swimming:
		name = "swim.gani"
	case a.playHidden:
	case a.playCarrying != "" && a.playMoving:
		name = "carry.gani"
	case a.playCarrying != "":
		name = "carrystill.gani"
	case pulling:
		name = a.pGani(4, "pull.gani")
	case sitting:
		name = a.pGani(2, "sit.gani")
	case a.playPushing:
		name = a.pGani(3, "push.gani")
	case a.playMoving:
		name = a.pGani(1, "walk.gani")
	}
	a.setPlayGani(name)
}
