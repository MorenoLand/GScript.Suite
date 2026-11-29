package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/fsutil"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

type gmapFile struct{ name, content string }

var gmapTilesetLine = regexp.MustCompile(`(?m)^TILESET\s`)

func gmapCoords(x, y, cx, cy int, lettered bool) string {
	if lettered {
		pair := func(i int) string { return string([]rune{rune(97 + i/26), rune(97 + i%26)}) }
		return pair(x-1) + "-" + pair(y-1)
	}
	offset := func(v, center int) int {
		if v >= center {
			return v - center
		}
		return center - v - 1
	}
	return fmt.Sprintf("%02d-%02d", offset(x, cx), offset(y, cy))
}

func gmapFiles(g *gmapGenTool) ([]gmapFile, string, error) {
	prefix := strings.TrimSpace(g.Name)
	number := func(s string) int { v, _ := strconv.Atoi(strings.TrimSpace(s)); return v }
	decimal := func(s string, fallback float64) float64 {
		if v, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && v != 0 {
			return v
		}
		return fallback
	}
	w, h, cx, cy := number(g.W), number(g.H), number(g.CX), number(g.CY)
	if prefix == "" || w < 1 || h < 1 || cx < 1 || cy < 1 {
		return nil, "", fmt.Errorf("Please fill in all fields with valid values.")
	}
	tileset := strings.TrimSpace(g.Tileset)
	if tileset == "" {
		tileset = "pics1.png"
		if g.Terrain {
			tileset = "picso.png"
		}
	}
	name := func(x, y int) string { return prefix + "_" + gmapCoords(x, y, cx, cy, !g.Numbered) + ".nw" }
	body := g.Template
	if body == "" {
		var board strings.Builder
		for i := range 64 {
			fmt.Fprintf(&board, "BOARD 0 %d 64 0 %s\n", i, strings.TrimSuffix(strings.Repeat("f/", 64), "/"))
		}
		body = board.String()
	}
	if !gmapTilesetLine.MatchString("GLEVNW01\n" + body) {
		kind := ""
		if g.Terrain {
			kind = " 5"
		}
		body += "TILESET " + tileset + kind + "\n"
	}
	var files []gmapFile
	var index strings.Builder
	fmt.Fprintf(&index, "GRMAP001\nWIDTH %d\nHEIGHT %d\nTILESET %s\nLEVELNAMES\n", w, h, tileset)
	for y := 1; y <= h; y++ {
		for x := 1; x <= w; x++ {
			content := "GLEVNW01\n" + body
			if g.Links {
				link := func(ok bool, dx, dy int, tail string) {
					if ok {
						content += "LINK " + name(x+dx, y+dy) + " " + tail + "\n"
					}
				}
				link(x > 1, -1, 0, "0 0 1 64 61 playery")
				link(x < w, 1, 0, "63 0 1 64 0 playery")
				link(y > 1, 0, -1, "0 0 64 1 playerx 61")
				link(y < h, 0, 1, "0 63 64 1 playerx 0")
			}
			index.WriteString("\"" + name(x, y) + "\"")
			if x < w {
				index.WriteByte(',')
			}
			files = append(files, gmapFile{name(x, y), content})
		}
		index.WriteByte('\n')
	}
	index.WriteString("LEVELNAMESEND\n")
	content := index.String()
	if g.Terrain {
		terrain, err := levelfmt.ParseGMap([]byte(content))
		if err != nil {
			return nil, "", err
		}
		seed := int64(decimal(g.Seed, 0))
		terrain.MapSeed = uint32(seed)
		terrain.MapHeight, terrain.MapChaos = decimal(g.Height, 0), decimal(g.Chaos, 0.6)
		terrain.LevelHeight, terrain.LevelChaos = decimal(g.LevH, 0), decimal(g.LevChaos, 0.6)
		terrain.Regenerate(true)
		content = string(terrain.SaveText())
	}
	return append(files, gmapFile{prefix + ".gmap", content}), prefix, nil
}

func (a *App) generateGmap(g *gmapGenTool) {
	files, prefix, err := gmapFiles(g)
	if err != nil {
		g.Status, g.Failed = err.Error(), true
		return
	}
	gmapName := files[len(files)-1].name
	if runtime.GOOS == "js" {
		var archive bytes.Buffer
		writer := zip.NewWriter(&archive)
		for _, f := range files {
			entry, err := writer.Create(f.name)
			if err == nil {
				_, err = entry.Write([]byte(f.content))
			}
			if err != nil {
				g.Status, g.Failed = err.Error(), true
				return
			}
		}
		if err := writer.Close(); err != nil {
			g.Status, g.Failed = err.Error(), true
			return
		}
		downloadFile(prefix+".zip", archive.Bytes())
		g.Status, g.Failed = fmt.Sprintf("Downloaded %s.zip (%d files).", prefix, len(files)), false
		if g.OpenAfter {
			a.openGeneratedGmap([]byte(files[len(files)-1].content), gmapName)
		}
		return
	}
	g.Status, g.Failed = "Generating...", false
	chooseFolder("Save Gmap Files To", func(dir string) {
		a.queueUI(func() {
			if dir == "" {
				g.Status = ""
			} else if err := writeGmapFiles(dir, files); err != nil {
				g.Status, g.Failed = err.Error(), true
			} else {
				g.Status = fmt.Sprintf("Saved %d files to folder.", len(files))
				if g.OpenAfter {
					a.openGeneratedGmap(nil, filepath.Join(dir, gmapName))
				}
			}
		})
		if a.win != nil {
			a.win.Invalidate()
		}
	})
}

func (a *App) chooseGmapTemplate() {
	set := func(name string, data []byte) {
		a.tool.gmapGen.TemplateName, a.tool.gmapGen.Template = name, string(data)
	}
	if runtime.GOOS == "js" {
		pickJSONFile(".nw", set)
		return
	}
	ex := a.explorer
	if ex == nil {
		return
	}
	go func() {
		rc, err := chooseFile(ex, ".nw")
		if err != nil || rc == nil {
			return
		}
		name := "template.nw"
		if f, ok := rc.(interface{ Name() string }); ok {
			name = filepath.Base(f.Name())
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return
		}
		a.queueUI(func() { set(name, data) })
		if a.win != nil {
			a.win.Invalidate()
		}
	}()
}

func writeGmapFiles(dir string, files []gmapFile) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		if err := fsutil.WriteFile(filepath.Join(dir, f.name), []byte(f.content)); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) openGeneratedGmap(data []byte, path string) {
	var ed *level.Editor
	var err error
	if data == nil {
		ed, err = level.Open(path)
	} else {
		ed, err = level.LoadData(data, path)
	}
	if err != nil {
		a.tool.gmapGen.Status, a.tool.gmapGen.Failed = err.Error(), true
		return
	}
	ed.CenterView(900, 620)
	a.addLevelTab(ed)
	a.active = len(a.docs) - 1
	a.showGmap = false
}
