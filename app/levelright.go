package app

import (
	"image"
	"slices"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// rightPressLevel applies the right button's canvas action and reports whether the press should pan instead.
func (a *App) rightPressLevel(ed *level.Editor, canvas image.Rectangle, info ui.ClickInfo) bool {
	if ed.Tool == level.ToolTerrain {
		return false
	}
	abs := info.Position.Add(canvas.Min)
	tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y)
	edit := func(idx int) {
		a.selectedObject, a.selectedObjects = idx, map[int]bool{idx: true}
		if ed.Level.Objects[idx].Type == levelfmt.ObjNPC && a.active >= 0 && a.active < len(a.docs) {
			a.openNPCEditor(a.docs[a.active], idx)
		} else {
			a.openObjectEditorAt(ed, idx)
		}
	}
	if i := slices.IndexFunc(ed.Level.Objects, func(o levelfmt.Object) bool {
		return o.Type == levelfmt.ObjLink && abs.In(objectScreenRect(ed, o, canvas, ed.Zoom))
	}); i >= 0 {
		edit(i)
		return false
	}
	if ed.Tool == level.ToolDraw && ok {
		if tile := ed.Level.GetTile(ed.Layer, tx, ty); tile >= 0 {
			a.pickTile(ed, tile)
		}
		return false
	}
	if idx := a.objectIndexAt(ed, abs, canvas, ed.Zoom); idx >= 0 {
		if o := ed.Level.Objects[idx]; o.Type == levelfmt.ObjNPC && !zeldaBlocked(ed, "placeNPC") {
			o.ID = ""
			a.pendingClone, a.pendingBuiltin, a.stampArmed = o, "clone", false
			a.status = "Click the level to place the copy"
		} else {
			edit(idx)
		}
		return false
	}
	if ed.Tool == level.ToolSelect && a.selection.Active {
		if x1, y1, x2, y2 := a.selection.Normalized(); ok && tx >= x1 && tx <= x2 && ty >= y1 && ty <= y2 {
			a.cloneSelection(ed, tx, ty)
			return false
		}
		a.cancelFloatingStamp()
	}
	return true
}

// cloneSelection lifts a copy of the selected tiles into a floating stamp that follows the held button.
func (a *App) cloneSelection(ed *level.Editor, tx, ty int) {
	x1, y1, x2, y2 := a.selection.Normalized()
	if a.floatEd != ed || a.moveTiles == nil {
		a.captureMoveTiles(ed)
	}
	tiles, w := a.selectionTiles()
	tiles = slices.Clone(tiles)
	a.commitFloatingStamp()
	a.moveTiles, a.moveW, a.moveH, a.resizeOrig = tiles, w, len(tiles)/w, nil
	a.selection = level.Selection{Active: true, X1: x1, Y1: y1, X2: x2, Y2: y2}
	a.floatEd, a.movingSel, a.resizingSel = ed, true, false
	a.moveStartX, a.moveStartY = tx, ty
	a.moveSelX1, a.moveSelY1, a.moveSelX2, a.moveSelY2 = x1, y1, x2, y2
	a.status = "Duplicated selection"
}

// pickTile makes a level tile the primary tile and shows it in the palette.
func (a *App) pickTile(ed *level.Editor, tile int) {
	ed.Primary, ed.Selected, ed.BrushW, ed.BrushH, a.stampArmed = tile, tile, 1, 1, false
	if ed.Tileset == nil {
		return
	}
	cols, cell := max(1, ed.Tileset.Bounds().Dx()/16), max(1, int(16*a.tilesetZoom))
	col, row := tile%cols, tile/cols
	a.paletteSel = image.Rect(col, row, col+1, row+1)
	reveal := func(scroll *int, at, view int) {
		if at < *scroll || at+cell > *scroll+view {
			*scroll = max(0, at+cell/2-view/2)
		}
	}
	reveal(&a.tilesetHScroll, col*cell, a.paletteRect.Dx())
	reveal(&a.tilesetScroll, row*cell, a.paletteRect.Dy())
	a.status = "Picked tile"
}
