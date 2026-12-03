// Command gotest runs go test with every test binary at a fixed path, so a
// firewall that allows programs one path at a time is asked once per
// package, not on every run. go test builds each test binary in a new
// temporary folder; tests that talk to a local fake server, and the live
// tests, then look like a new program each time.
//
//	go run ./tools/gotest ./...                 # same flags as go test
//	go run ./tools/gotest -tags lite ./...
//	LINECLI_LIVE=1 go run ./tools/gotest -run Live -v ./internal/line
//
// The binary of package internal/line runs as build/test/internal_line.test.exe.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// execEnv marks the run in which go test hands this program a test binary.
const execEnv = "LINECLI_GOTEST_EXEC"

func main() {
	if os.Getenv(execEnv) == "1" {
		os.Exit(runTest(os.Args[1], os.Args[2:]))
	}
	self, err := os.Executable()
	if err != nil {
		fail(err)
	}
	cmd := exec.Command("go", append([]string{"test", "-exec", self}, os.Args[1:]...)...)
	cmd.Env = append(os.Environ(), execEnv+"=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	os.Exit(exitCode(cmd.Run()))
}

// runTest copies a test binary to its fixed path and runs it in the
// package's folder, where go test starts it.
func runTest(bin string, args []string) int {
	dir, err := os.Getwd()
	if err != nil {
		fail(err)
	}
	root, err := moduleRoot(dir)
	if err != nil {
		fail(err)
	}
	fixed := filepath.Join(root, "build", "test", binName(root, dir))
	if err := copyFile(bin, fixed); err != nil {
		fail(err)
	}
	cmd := exec.Command(fixed, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return exitCode(cmd.Run())
}

// binName names a package's test binary by its folder: internal_line.test.exe.
func binName(root, dir string) string {
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		rel = "root"
	}
	return strings.ReplaceAll(filepath.ToSlash(rel), "/", "_") + ".test.exe"
}

func moduleRoot(dir string) (string, error) {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d, nil
		}
		if filepath.Dir(d) == d {
			return "", errors.New("no go.mod above " + dir)
		}
	}
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("%w (is %s still running?)", err, filepath.Base(dst))
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func exitCode(err error) int {
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee):
		return ee.ExitCode()
	}
	fmt.Fprintln(os.Stderr, "gotest:", err)
	return 1
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gotest:", err)
	os.Exit(1)
}
