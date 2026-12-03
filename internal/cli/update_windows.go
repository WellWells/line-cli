package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/WellWells/line-cli/internal/line"
)

// installShell is where the person runs the install command.
const installShell = "PowerShell"

// installCommand is the PowerShell command that updates the install holding
// exe; store is the default install folder.
func installCommand(exe, store string) string {
	cmd := "irm https://github.com/" + updateRepo + "/releases/latest/download/install.ps1 | iex"
	dir := filepath.Dir(exe)
	root := filepath.Dir(dir)
	if strings.EqualFold(filepath.Base(dir), "bin") && !strings.EqualFold(root, store) {
		return "$env:LINECLI_INSTALL_DIR='" + strings.ReplaceAll(root, "'", "''") + "'; " + cmd
	}
	return cmd
}

func updateCommand() string {
	exe, err := os.Executable()
	if err != nil {
		exe = ""
	}
	return installCommand(exe, line.StoreDir())
}

// runInstaller runs the install command in Windows PowerShell with its output
// on w (a test seam: tests never run it). The installer renames a running
// program aside, so it can replace the line-cli that started it.
var runInstaller = func(command string, w io.Writer) error {
	ps := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	c := exec.Command(ps, "-NoProfile", "-Command", command)
	c.Stdout, c.Stderr = w, w
	return c.Run()
}
