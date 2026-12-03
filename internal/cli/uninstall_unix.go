//go:build !windows

package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/WellWells/line-cli/internal/line"
)

// installMarker, in line-cli's folder, holds the path of the line program
// install.sh installed: line uninstall removes that program and no other.
const installMarker = "install-path.txt"

// uninstallPlan is what line uninstall removes: the program and line-cli's
// folder, which is all line-cli's own. The folder the program is in may hold
// other programs, so it stays.
type uninstallPlan struct {
	program, store string
	targets        []string // what the person is told, and what must be gone at the end
}

// newUninstallPlan refuses any program but the one install.sh installed, so a
// build run from a repository or a temporary folder can never delete itself.
func newUninstallPlan(exe, store string, readFile func(string) ([]byte, error)) (*uninstallPlan, error) {
	b, err := readFile(filepath.Join(store, installMarker))
	if exe == "" || err != nil || strings.TrimSpace(string(b)) != exe {
		return nil, invalid("line uninstall removes an installed line-cli, and this program is not one: " + exe)
	}
	return &uninstallPlan{program: exe, store: store, targets: []string{exe, store}}, nil
}

func (rc *runCtx) uninstall(args []string) int {
	fs := newFlags("uninstall")
	yes := fs.Bool("yes", false, "")
	y := fs.Bool("y", false, "")
	if err := parseArgs(fs, args, "yes", "y"); err != nil {
		return rc.fail(err)
	}
	if fs.NArg() > 0 {
		return rc.fail(invalid(fmt.Sprintf("unexpected argument(s) %q", fs.Args())))
	}
	p, err := newUninstallPlan(installedProgram(), line.StoreDir(), os.ReadFile)
	if err != nil {
		return rc.fail(err)
	}
	if !*yes && !*y {
		if !canPrompt() {
			return rc.fail(invalid("line uninstall deletes line-cli, its saved logins and its downloads; add -y to go ahead"))
		}
		if !rc.confirmUninstall(p.targets, userLang()) {
			return rc.fail(errors.New("cancelled; nothing was removed"))
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return rc.fail(err)
	}
	res := uninstallResult{Removed: p.targets, Skills: newSkillSetup(os.Getenv, home).uninstall()}
	var problems []string
	for _, r := range res.Skills {
		if r.Status == "failed" {
			problems = append(problems, r.Path+": "+r.Note)
		}
	}
	// The key that opens the saved logins goes with them.
	if err := line.RemoveKeychainKey(); err != nil {
		problems = append(problems, err.Error())
	}
	// A running program can be deleted here; it goes on running until it exits.
	if err := os.Remove(p.program); err != nil && !errors.Is(err, os.ErrNotExist) {
		problems = append(problems, err.Error())
	}
	if err := os.RemoveAll(p.store); err != nil {
		problems = append(problems, err.Error())
	}
	for _, t := range p.targets {
		if _, err := os.Lstat(t); !errors.Is(err, os.ErrNotExist) {
			problems = append(problems, t+" is still there")
		}
	}
	if len(problems) > 0 {
		return rc.fail(errors.New("line-cli was only partly removed: " + strings.Join(problems, "; ")))
	}
	if !rc.text {
		return rc.emit(res)
	}
	for _, t := range res.Removed {
		fmt.Fprintln(rc.out, t)
	}
	return 0
}
