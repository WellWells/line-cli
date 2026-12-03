//go:build !windows

package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// installShell is where the person runs the install command.
const installShell = "a terminal"

// installedProgram is the path of the line program that started this run,
// with links resolved, or "" when it cannot be told.
func installedProgram() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return exe
}

// defaultInstallDir is the folder install.sh puts line in by default.
func defaultInstallDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "bin")
}

// installCommand is the shell command that updates the install holding exe;
// dir is the default install folder.
func installCommand(exe, dir string) string {
	cmd := "curl -fsSL https://github.com/" + updateRepo + "/releases/latest/download/install.sh | "
	if at := filepath.Dir(exe); filepath.Base(exe) == "line" && at != dir {
		return cmd + "LINECLI_INSTALL_DIR=" + shellQuote(at) + " sh"
	}
	return cmd + "sh"
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func updateCommand() string { return installCommand(installedProgram(), defaultInstallDir()) }

// runInstaller runs the install command in /bin/sh with its output on w (a test
// seam: tests never run it). The installer moves the new program over the old
// one, so the line that started it keeps running until it exits.
var runInstaller = func(command string, w io.Writer) error {
	c := exec.Command("/bin/sh", "-c", command)
	c.Stdout, c.Stderr = w, w
	return c.Run()
}
