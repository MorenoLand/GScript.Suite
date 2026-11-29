package gani

import (
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/MorenoLand/GScript.Suite2/fsutil"
)

// ExportVideo renders the animation to MP4 or WebM using ffmpeg.
func ExportVideo(a *Animation, path, format string) error {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("ffmpeg not found in PATH")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = "."
	}
	dir, err := os.MkdirTemp(filepath.Join(cache, "gsuite2"), "export-*")
	if err != nil {
		_ = os.MkdirAll(filepath.Join(cache, "gsuite2"), 0o755)
		dir, err = os.MkdirTemp(filepath.Join(cache, "gsuite2"), "export-*")
		if err != nil {
			return err
		}
	}
	defer os.RemoveAll(dir)
	for i := range a.Frames {
		img := RenderImage(a, i, 2, 3)
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("frame%04d.png", i)))
		if err != nil {
			return err
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}
	codec := []string{"-c:v", "libx264", "-pix_fmt", "yuv420p"}
	if format == "webm" {
		codec = []string{"-c:v", "libvpx-vp9", "-pix_fmt", "yuv420p", "-b:v", "0", "-crf", "30"}
	}
	args := []string{"-y", "-framerate", "20", "-i", filepath.Join(dir, "frame%04d.png")}
	args = append(args, codec...)
	out := filepath.Join(dir, "out."+format)
	args = append(args, out)
	cmd := exec.Command(ffmpeg, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		return err
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return err
	}
	return fsutil.WriteFile(path, data)
}
