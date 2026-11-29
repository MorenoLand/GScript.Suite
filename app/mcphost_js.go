package app

import (
	"image"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

type mcpHost struct{}

func (h *mcpHost) forget(*Doc) {}

func (a *App) mcpButtons() []utilBtn                { return nil }
func (a *App) drawMCP(*ui.Context, image.Rectangle) {}
func (a *App) closeMCP()                            {}
func (a *App) mcpOpen() bool                        { return false }
