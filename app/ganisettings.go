package app

import (
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func ganiInput(gv *ganiView, key string, def string) *ui.InputState {
	if gv.inputs == nil {
		gv.inputs = map[string]*ui.InputState{}
	}
	if gv.inputs[key] == nil {
		in := &ui.InputState{}
		in.SetText(def)
		gv.inputs[key] = in
	}
	return gv.inputs[key]
}

func selectedPiece(an *gani.Animation, gv *ganiView) *gani.Piece {
	if an == nil || gv.frame < 0 || gv.frame >= len(an.Frames) {
		return nil
	}
	dir := gv.dir
	if dir < 0 || dir > 3 {
		dir = 2
	}
	pieces := an.Frames[gv.frame].Dirs[dir]
	if gv.pieceSel >= 0 && gv.pieceSel < len(pieces) {
		return &pieces[gv.pieceSel]
	}
	for i := range pieces {
		if pieces[i].SpriteIndex == gv.selected {
			return &pieces[i]
		}
	}
	return nil
}
