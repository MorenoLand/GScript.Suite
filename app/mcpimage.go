//go:build !js

package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"

	"github.com/MorenoLand/GScript.Suite2/mcp"
)

const mcpMaxImageBytes = 3 * 1024 * 1024

func mcpResize(img image.Image, scale float64, smooth bool, background color.Color) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, max(1, int(math.Round(float64(b.Dx())*scale))), max(1, int(math.Round(float64(b.Dy())*scale)))))
	if background != nil {
		draw.Draw(out, out.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	}
	scaler := draw.Scaler(draw.NearestNeighbor)
	if smooth {
		scaler = draw.ApproxBiLinear
	}
	scaler.Scale(out, out.Bounds(), img, b, draw.Over, nil)
	return out
}

func mcpPicture(img image.Image) mcp.Part {
	var buf bytes.Buffer
	kind := "image/png"
	err := png.Encode(&buf, img)
	source := image.Image(mcpResize(img, 1, false, color.RGBA{0x1b, 0x1b, 0x1b, 0xff}))
	for attempt := 0; err == nil && buf.Len() > mcpMaxImageBytes && attempt < 8; attempt++ {
		buf.Reset()
		kind = "image/jpeg"
		err = jpeg.Encode(&buf, source, &jpeg.Options{Quality: 85})
		source = mcpResize(source, 0.8, true, nil)
	}
	if err != nil {
		return mcp.Part{Type: "text", Text: "The picture could not be encoded: " + err.Error()}
	}
	return mcp.Part{Type: "image", Data: base64.StdEncoding.EncodeToString(buf.Bytes()), MimeType: kind}
}

type mcpShot struct {
	part          mcp.Part
	width, height int
	scale         float64
}

func mcpCanvasImage(img image.Image, maxSize int) (mcpShot, error) {
	if img == nil || img.Bounds().Empty() {
		return mcpShot{}, mcp.Failf("There is nothing to capture: the canvas is empty.")
	}
	if maxSize <= 0 {
		maxSize = 1024
	}
	scale := math.Min(1, float64(maxSize)/float64(max(img.Bounds().Dx(), img.Bounds().Dy())))
	if scale < 1 {
		img = mcpResize(img, scale, scale < 0.5, nil)
	}
	return mcpShot{mcpPicture(img), img.Bounds().Dx(), img.Bounds().Dy(), scale}, nil
}

func mcpSavePNG(img image.Image, target string) (string, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	if err := mcpWriteFile(target, buf.Bytes()); err != nil {
		return "", err
	}
	return mcpSlash(target), nil
}

func mcpWriteFile(target string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return mcp.Failf("Could not write %s: %v", target, err)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return mcp.Failf("Could not write %s: %v", target, err)
	}
	return nil
}

func mcpSlash(p string) string { return strings.ReplaceAll(p, "\\", "/") }

func mcpAbsolute(value, name string) (string, error) {
	if !filepath.IsAbs(value) && !strings.HasPrefix(value, "/") {
		return "", mcp.Failf("%s must be an absolute path, got %q. Call app_get_state for the home, documents and workspace directories.", name, value)
	}
	return filepath.Clean(value), nil
}

func mcpBase64(content string) ([]byte, error) {
	if i := strings.IndexByte(content, ','); strings.HasPrefix(content, "data:") && i >= 0 {
		content = content[i+1:]
	}
	data, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(content), ""))
	if err != nil {
		return nil, mcp.Failf("content is not valid base64")
	}
	return data, nil
}

func mustJSON(value any) json.RawMessage {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return data
}
