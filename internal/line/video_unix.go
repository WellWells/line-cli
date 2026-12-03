//go:build !windows

package line

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// A video's preview is the frame macOS shows for it in Finder, from Quick Look
// (qlmanage -t), so line-cli needs no video decoder of its own.

// qlmanage is Quick Look's command; tests may point it elsewhere.
var qlmanage = "/usr/bin/qlmanage"

// videoFrame returns the preview frame Quick Look makes for a video, at most
// side pixels on its longer side.
func videoFrame(path string, side int, timeout time.Duration) (image.Image, error) {
	dir, err := os.MkdirTemp("", "linecli-frame-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	// qlmanage reports on stdout and stderr and exits 0 either way; the
	// picture it writes, <name>.png in dir, is the only answer that counts.
	cmd := exec.CommandContext(ctx, qlmanage, "-t", "-s", strconv.Itoa(side), "-o", dir, path)
	if err := cmd.Run(); ctx.Err() != nil {
		return nil, errors.New("macOS did not make a preview frame in time")
	} else if errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("macOS's Quick Look (qlmanage) is not available to make a preview frame")
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.Base(path)+".png"))
	if err != nil {
		return nil, errors.New("macOS has no preview frame for this video")
	}
	return decodeFrame(data)
}

// decodeFrame reads the PNG Quick Look wrote, refusing one too large to handle.
func decodeFrame(data []byte) (image.Image, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, errors.New("macOS returned an unreadable preview frame")
	}
	if cfg.Width*cfg.Height > maxPhotoPixels {
		return nil, errors.New("macOS returned an oversized preview frame")
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("macOS returned an unreadable preview frame")
	}
	return img, nil
}
