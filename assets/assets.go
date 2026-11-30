// Package assets embeds and decodes every runtime asset copied from the
// Wails GSuite tree. The embedded tree is the single source of truth for fonts,
// images, ganis, levels, sounds and icons.
package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// FS returns the embedded fallback asset filesystem.
func Data() embed.FS { return embedded }

var (
	rootOnce sync.Once
	rootPath string
)

// externalRoot returns the first complete on-disk data directory.
func externalRoot() string {
	rootOnce.Do(func() {
		var roots []string
		if env := os.Getenv("GSUITE2_DATA"); env != "" {
			roots = append(roots, env)
		}
		if cwd, err := os.Getwd(); err == nil {
			roots = append(roots,
				filepath.Join(cwd, "data"),
				filepath.Join(cwd, "assets", "data"),
				filepath.Join(cwd, "..", "assets", "data"),
			)
		}
		if exe, err := os.Executable(); err == nil {
			roots = append(roots, filepath.Join(filepath.Dir(exe), "data"))
		}
		for _, r := range roots {
			if st, err := os.Stat(filepath.Join(r, "images", "pics1.png")); err == nil && !st.IsDir() {
				rootPath = r
				return
			}
		}
	})
	return rootPath
}

// Read returns a file from the on-disk data directory, then the embedded
// fallback. Desktop builds keep the large media tree external so the executable
// stays small.
func Read(name string) ([]byte, error) {
	name = filepathSlash(name)
	if root := externalRoot(); root != "" {
		if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))); err == nil {
			return data, nil
		}
	}
	return embedded.ReadFile(path.Join("data", name))
}

// Open opens a file below the data directory.
func Open(name string) (io.ReadCloser, error) {
	name = filepathSlash(name)
	if root := externalRoot(); root != "" {
		if f, err := os.Open(filepath.Join(root, filepath.FromSlash(name))); err == nil {
			return f, nil
		}
	}
	return embedded.Open(path.Join("data", name))
}

func filepathSlash(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.TrimPrefix(p, "/")
	p = strings.TrimPrefix(p, "data/")
	return p
}

// FontData returns the raw TTF bytes for an embedded font.
func FontData(name string) ([]byte, error) {
	return Read(path.Join("fonts", name))
}

// FontNames lists font files.
func FontNames() []string {
	var out []string
	for _, f := range ListFiles("fonts") {
		out = append(out, filepath.Base(f))
	}
	sort.Strings(out)
	return out
}

var (
	imgMu      sync.Mutex
	imgCache   = map[string]image.Image{}
	imgMissing = map[string]imageMiss{}
	retained   sync.Map
)

// Retain marks an image whose pixels never change, so its GPU upload can be reused.
func Retain(img image.Image) { retained.Store(img, true) }

// Release drops the mark set by Retain.
func Release(img image.Image) { retained.Delete(img) }

// Retained reports whether an image was marked with Retain.
func Retained(img image.Image) bool {
	switch img.(type) {
	case *image.RGBA, *image.NRGBA, *image.Paletted, *image.YCbCr, *image.Gray, *image.RGBA64, *image.NRGBA64, *image.Gray16, *image.CMYK:
		_, ok := retained.Load(img)
		return ok
	}
	return false
}

// Image decodes and caches an embedded PNG/GIF/JPEG/BMP. A path with or
// without its extension resolves to the first matching file.
func Image(name string) (image.Image, error) {
	name = filepathSlash(name)
	imgMu.Lock()
	defer imgMu.Unlock()
	if img, ok := imgCache[name]; ok {
		return img, nil
	}
	if miss, ok := imgMissing[name]; ok && time.Since(miss.at) < 5*time.Second {
		return nil, miss.err
	}
	candidates := []string{name}
	if path.Ext(name) == "" {
		candidates = []string{name + ".png", name + ".gif", name + ".jpg", name + ".bmp"}
	}
	var lastErr error = fmt.Errorf("image %q not found", name)
	for _, cand := range candidates {
		data, err := Read(cand)
		if err != nil {
			if data, err = readWorkspace(cand); err != nil {
				lastErr = err
				continue
			}
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			lastErr = fmt.Errorf("decode %s: %w", cand, err)
			continue
		}
		imgCache[name] = img
		delete(imgMissing, name)
		Retain(img)
		return img, nil
	}
	imgMissing[name] = imageMiss{lastErr, time.Now()}
	return nil, lastErr
}

type imageMiss struct {
	err error
	at  time.Time
}

// ImageExists reports whether an embedded image exists.
func ImageExists(name string) bool {
	_, err := Image(name)
	return err == nil
}

// ListImages lists image files below a directory (e.g. "images").
func ListImages(dir string) []string {
	dir = filepathSlash(dir)
	var out []string
	for _, f := range ListFiles(dir) {
		switch strings.ToLower(path.Ext(f)) {
		case ".png", ".gif", ".jpg", ".jpeg", ".bmp":
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

// ListFiles lists files below a directory.
func ListFiles(dir string) []string {
	dir = filepathSlash(dir)
	if root := externalRoot(); root != "" {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err == nil {
			var out []string
			for _, e := range entries {
				if !e.IsDir() {
					out = append(out, path.Join(dir, e.Name()))
				}
			}
			sort.Strings(out)
			return out
		}
	}
	entries, err := embedded.ReadDir(path.Join("data", dir))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, path.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out
}

var (
	iconMu    sync.Mutex
	iconCache = map[iconKey]*image.RGBA{}
)

type iconKey struct {
	name   string
	size   int
	col    color.NRGBA
	tinted bool
}

// Icon renders a monochrome SVG icon at the given pixel size, tinted to white
// with the alpha mask of the source. Cache keys include the size.
func Icon(name string, size int) *image.RGBA {
	if size < 1 {
		size = 1
	}
	key := iconKey{name: name, size: size}
	iconMu.Lock()
	defer iconMu.Unlock()
	if img, ok := iconCache[key]; ok {
		return img
	}
	base := strings.TrimSuffix(filepathBase(name), ".svg")
	if data, err := Read(path.Join("icons-png", base+".png")); err == nil {
		if src, _, err := image.Decode(bytes.NewReader(data)); err == nil {
			dst := image.NewRGBA(image.Rect(0, 0, size, size))
			xdraw.NearestNeighbor.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Src, nil)
			iconCache[key] = dst
			Retain(dst)
			return dst
		}
	}
	iconCache[key] = nil
	return nil
}

func filepathBase(name string) string {
	if i := strings.LastIndexAny(name, `\/`); i >= 0 {
		return name[i+1:]
	}
	return name
}

// IconTinted rasterizes an icon and replaces its RGB with col while retaining
// the source alpha mask.
func IconTinted(name string, size int, col color.NRGBA) *image.RGBA {
	key := iconKey{name, size, color.NRGBA{R: col.R, G: col.G, B: col.B}, true}
	iconMu.Lock()
	cached, ok := iconCache[key]
	iconMu.Unlock()
	if ok {
		return cached
	}
	src := Icon(name, size)
	if src == nil {
		return nil
	}
	iconMu.Lock()
	defer iconMu.Unlock()
	dst := image.NewRGBA(src.Bounds())
	for y := 0; y < src.Bounds().Dy(); y++ {
		for x := 0; x < src.Bounds().Dx(); x++ {
			_, _, _, a16 := src.At(x, y).RGBA()
			a := uint8(a16 >> 8)
			i := dst.PixOffset(x, y)
			dst.Pix[i+0] = uint8(uint16(col.R) * uint16(a) / 255)
			dst.Pix[i+1] = uint8(uint16(col.G) * uint16(a) / 255)
			dst.Pix[i+2] = uint8(uint16(col.B) * uint16(a) / 255)
			dst.Pix[i+3] = a
		}
	}
	iconCache[key] = dst
	Retain(dst)
	return dst
}

// Changelog returns the bundled changelog JSON.
func Changelog() ([]byte, error) { return Read("changelog.json") }

// Favicon returns the application icon as a decoded image.
func Favicon() image.Image {
	img, err := Image("favicon.png")
	if err != nil {
		return image.NewRGBA(image.Rect(0, 0, 32, 32))
	}
	return img
}

// ReadWorkspace returns a file from the selected working directory.
func ReadWorkspace(name string) ([]byte, error) { return readWorkspace(filepathSlash(name)) }
