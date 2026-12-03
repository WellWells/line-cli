//go:build !windows

package line

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func framePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// fakeQuickLook points qlmanage at a script that does what Quick Look does:
// qlmanage -t -s SIDE -o DIR PATH writes DIR/<PATH's name>.png.
func fakeQuickLook(t *testing.T, script string) {
	t.Helper()
	ql := filepath.Join(t.TempDir(), "qlmanage")
	if err := os.WriteFile(ql, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	saved := qlmanage
	qlmanage = ql
	t.Cleanup(func() { qlmanage = saved })
}

func TestVideoFrameFromQuickLook(t *testing.T) {
	src := filepath.Join(t.TempDir(), "frame.png")
	if err := os.WriteFile(src, framePNG(t, 32, 18), 0o600); err != nil {
		t.Fatal(err)
	}
	video := filepath.Join(t.TempDir(), "clip one.mp4")
	fakeQuickLook(t, `[ "$1 $2 $3 $4" = "-t -s 480 -o" ] && cp '`+src+`' "$5/$(basename "$6").png"`)
	img, err := videoFrame(video, 480, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 32 || b.Dy() != 18 {
		t.Fatalf("frame %v", b)
	}

	fakeQuickLook(t, "exit 0")
	if _, err := videoFrame(video, 480, 5*time.Second); err == nil || !strings.Contains(err.Error(), "no preview frame") {
		t.Fatalf("no picture: %v", err)
	}
	fakeQuickLook(t, "sleep 5")
	if _, err := videoFrame(video, 480, 100*time.Millisecond); err == nil || !strings.Contains(err.Error(), "in time") {
		t.Fatalf("slow: %v", err)
	}
	qlmanage = filepath.Join(t.TempDir(), "missing")
	if _, err := videoFrame(video, 480, 5*time.Second); err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("no Quick Look: %v", err)
	}
}

func TestDecodeFrame(t *testing.T) {
	if _, err := decodeFrame([]byte("not a png")); err == nil {
		t.Fatal("decoded junk")
	}
	if _, err := decodeFrame(framePNG(t, 4, 4)); err != nil {
		t.Fatal(err)
	}
	// A header claiming a huge picture is refused before decoding.
	big := framePNG(t, 4, 4)
	copy(big[16:24], []byte{0, 0, 0x27, 0x10, 0, 0, 0x27, 0x10}) // 10000 x 10000
	binary.BigEndian.PutUint32(big[29:33], crc32.ChecksumIEEE(big[12:29]))
	if _, err := decodeFrame(big); err == nil || !strings.Contains(err.Error(), "oversized") {
		t.Fatalf("oversized frame: %v", err)
	}
}
