// Command dist builds the release files into dist/, as they are published on
// GitHub Releases: line-cli_windows_amd64.zip (bin/linecli.exe, the program;
// cmd/line.exe, the line command that runs it; README.md and so on),
// line-cli_darwin_arm64.tar.gz and line-cli_darwin_amd64.tar.gz (line, the
// program, and the same documents), install.ps1, install.sh and checksums.txt.
// With -install it then runs this system's install script on those files the
// way "irm .../install.ps1 | iex" or "curl .../install.sh | sh" installs a
// release, so each build is installed on this computer with one command:
//
//	go run ./tools/dist -install
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	asset    = "line-cli_windows_amd64.zip"
	script   = "install.ps1"
	shScript = "install.sh"
	sumFile  = "checksums.txt"
)

// programs are built into the zip at the paths they get when installed: only
// cmd goes on PATH, so 'linec' + Tab completes nothing.
var programs = []struct{ pkg, zipPath string }{
	{"./cmd/linecli", "bin/linecli.exe"},
	{"./cmd/line", "cmd/line.exe"},
}

// macArches are the Macs a release has a build for. On macOS the program is
// the line command itself; there is no launcher.
var macArches = []string{"arm64", "amd64"}

// macProgram is the program's name in a macOS archive, and once installed.
const macProgram = "line"

// macAsset is the macOS archive for arch, as install.sh names it.
func macAsset(arch string) string { return "line-cli_darwin_" + arch + ".tar.gz" }

// documents go into the zip beside the programs. Each is required: a release
// without its license terms must not build.
var documents = []string{"README.md", "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.txt"}

type file struct {
	Name string
	Data []byte
	Exec bool // a program: executable in a tar archive
}

// writeTarGz writes the files into a gzip-compressed tar archive, each stamped
// with mtime, programs executable.
func writeTarGz(w io.Writer, files []file, mtime time.Time) error {
	zw := gzip.NewWriter(w)
	zw.ModTime = mtime
	tw := tar.NewWriter(zw)
	for _, f := range files {
		mode := int64(0o644)
		if f.Exec {
			mode = 0o755
		}
		h := &tar.Header{Name: f.Name, Mode: mode, Size: int64(len(f.Data)), ModTime: mtime, Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if _, err := tw.Write(f.Data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return zw.Close()
}

// writeZip writes the files into a zip archive, each stamped with mtime.
func writeZip(w io.Writer, files []file, mtime time.Time) error {
	zw := zip.NewWriter(w)
	for _, f := range files {
		h := &zip.FileHeader{Name: f.Name, Method: zip.Deflate, Modified: mtime}
		h.SetMode(0o644)
		fw, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := fw.Write(f.Data); err != nil {
			return err
		}
	}
	return zw.Close()
}

// writeChecksums writes checksums.txt into dir in the sha256sum format
// install.ps1 and install.sh read: "<sha256>  <name>", one line per file, sorted by name.
func writeChecksums(dir string, names []string) error {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	var b strings.Builder
	for _, n := range sorted {
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), n)
	}
	return os.WriteFile(filepath.Join(dir, sumFile), []byte(b.String()), 0o644)
}

// buildTime is SOURCE_DATE_EPOCH when set, for reproducible archives, else now.
func buildTime() time.Time {
	if s := os.Getenv("SOURCE_DATE_EPOCH"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return time.Unix(n, 0).UTC()
		}
	}
	return time.Now().UTC()
}

// build builds pkg for goos/goarch into out and returns the program.
func build(out, pkg, goos, goarch string) ([]byte, error) {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", out, pkg)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+goarch)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("build %s for %s/%s: %w", pkg, goos, goarch, err)
	}
	return os.ReadFile(out)
}

// install runs this system's install script from dist, with
// LINECLI_DOWNLOAD_URL pointing it at dist instead of GitHub.
func install(dist string) error {
	switch runtime.GOOS {
	case "windows":
		return installWindows(dist)
	case "darwin":
		cmd := exec.Command("/bin/sh", filepath.Join(dist, shScript))
		cmd.Env = append(os.Environ(), "LINECLI_DOWNLOAD_URL="+dist)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		return cmd.Run()
	}
	return errors.New("-install works on Windows and macOS only")
}

// installWindows runs dist's install.ps1 through Invoke-Expression, as
// irm | iex does.
func installWindows(dist string) error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		"[IO.File]::ReadAllText($env:LINECLI_INSTALL_SCRIPT) | Invoke-Expression")
	// Windows PowerShell started from PowerShell 7 inherits its PSModulePath and
	// then cannot load its own modules; without it, it uses its default.
	var env []string
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); !strings.EqualFold(name, "PSModulePath") {
			env = append(env, kv)
		}
	}
	cmd.Env = append(env, "LINECLI_DOWNLOAD_URL="+dist, "LINECLI_INSTALL_SCRIPT="+filepath.Join(dist, script))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func run() error {
	out := flag.String("out", "dist", "output directory")
	doInstall := flag.Bool("install", false, "then install the build on this computer with its install script")
	flag.Parse()

	if _, err := os.Stat("go.mod"); err != nil {
		return errors.New("run from the repository root")
	}
	dist, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dist, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "linecli-dist-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	var docs []file
	for _, name := range documents {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		docs = append(docs, file{Name: name, Data: data})
	}
	mtime := buildTime()

	var files []file
	for _, p := range programs {
		data, err := build(filepath.Join(tmp, "windows", filepath.FromSlash(p.zipPath)), p.pkg, "windows", "amd64")
		if err != nil {
			return err
		}
		files = append(files, file{Name: p.zipPath, Data: data, Exec: true})
	}
	if err := writeAsset(filepath.Join(dist, asset), func(w io.Writer) error { return writeZip(w, append(files, docs...), mtime) }); err != nil {
		return err
	}
	assets := []string{asset}
	for _, arch := range macArches {
		data, err := build(filepath.Join(tmp, "darwin-"+arch, macProgram), "./cmd/linecli", "darwin", arch)
		if err != nil {
			return err
		}
		files := append([]file{{Name: macProgram, Data: data, Exec: true}}, docs...)
		if err := writeAsset(filepath.Join(dist, macAsset(arch)), func(w io.Writer) error { return writeTarGz(w, files, mtime) }); err != nil {
			return err
		}
		assets = append(assets, macAsset(arch))
	}
	for _, name := range []string{script, shScript} {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dist, name), data, 0o644); err != nil {
			return err
		}
	}
	if err := writeChecksums(dist, append(assets, script, shScript)); err != nil {
		return err
	}
	for _, a := range assets {
		fi, err := os.Stat(filepath.Join(dist, a))
		if err != nil {
			return err
		}
		fmt.Printf("%s  %.1f MB\n", filepath.Join(dist, a), float64(fi.Size())/1e6)
	}
	if *doInstall {
		return install(dist)
	}
	return nil
}

// writeAsset creates path and fills it with write.
func writeAsset(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = write(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "dist:", err)
		os.Exit(1)
	}
}
