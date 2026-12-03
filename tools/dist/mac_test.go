package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestTarGzKeepsProgramsExecutable(t *testing.T) {
	mtime := time.Date(2026, 1, 2, 3, 4, 6, 0, time.UTC)
	var buf bytes.Buffer
	if err := writeTarGz(&buf, []file{{Name: macProgram, Data: []byte("BIN"), Exec: true}, {Name: "README.md", Data: []byte("hi")}}, mtime); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !zr.ModTime.Equal(mtime) {
		t.Errorf("gzip time %v", zr.ModTime)
	}
	tr := tar.NewReader(zr)
	var got []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(tr)
		if !h.ModTime.Equal(mtime) || h.Typeflag != tar.TypeReg {
			t.Errorf("%s: time %v type %c", h.Name, h.ModTime, h.Typeflag)
		}
		got = append(got, h.Name+":"+string(b)+":"+os.FileMode(h.Mode).String())
	}
	if strings.Join(got, ",") != "line:BIN:-rwxr-xr-x,README.md:hi:-rw-r--r--" {
		t.Fatalf("entries %v", got)
	}
}

// install.sh is run by curl | sh: it must stay ASCII POSIX sh, run nothing
// until it has all arrived, need no administrator rights and fetch the
// archives dist writes.
func TestInstallShellScript(t *testing.T) {
	path := filepath.Join("..", "..", shScript)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range b {
		if c > 0x7e || (c < 0x20 && c != '\n' && c != '\t') {
			t.Fatalf("install.sh byte %d is 0x%02x; keep the script ASCII with LF line ends", i, c)
		}
	}
	s := string(b)
	if !strings.HasPrefix(s, "#!/bin/sh\n") || !strings.HasSuffix(s, "\nmain \"$@\"\n") {
		t.Error("install.sh must be #!/bin/sh and do its work from main on the last line, so a cut-off download runs nothing")
	}
	for _, arch := range macArches {
		if want := macAsset(arch); !strings.Contains(s, "arch="+arch) || !strings.Contains(s, `asset="line-cli_darwin_$arch.tar.gz"`) || want != "line-cli_darwin_"+arch+".tar.gz" {
			t.Errorf("install.sh does not fetch %s", want)
		}
	}
	for _, want := range []string{sumFile, `"$tmp/files/` + macProgram + `"`, "install-path.txt", "skill install"} {
		if !strings.Contains(s, want) {
			t.Errorf("install.sh lacks %s", want)
		}
	}
	for _, bad := range []string{"sudo", "/usr/local", "ln -s", "bash", "[[", "local ", "function "} {
		if strings.Contains(s, bad) {
			t.Errorf("install.sh uses %q: it must be plain POSIX sh and need no administrator rights", bad)
		}
	}
	if regexp.MustCompile(`(?m)^[^#]*\becho\b.*-[ne]\b`).MatchString(s) {
		t.Error("install.sh uses echo options, which differ between shells; use printf")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh to check the syntax with")
	}
	if out, err := exec.Command(sh, "-n", path).CombinedOutput(); err != nil {
		t.Fatalf("sh -n install.sh: %v %s", err, out)
	}
}
