//go:build !windows

package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// line uninstall removes only the program install.sh recorded.
func TestUninstallPlanNeedsTheInstalledProgram(t *testing.T) {
	store := t.TempDir()
	exe := "/Users/a/.local/bin/line"
	marker := filepath.Join(store, installMarker)
	if _, err := newUninstallPlan(exe, store, os.ReadFile); err == nil {
		t.Fatal("planned without an install record")
	}
	if err := os.WriteFile(marker, []byte("/Users/a/src/line-cli/line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newUninstallPlan(exe, store, os.ReadFile); err == nil {
		t.Fatal("planned for a program other than the installed one")
	}
	if err := os.WriteFile(marker, []byte(exe+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newUninstallPlan("", store, os.ReadFile); err == nil {
		t.Fatal("planned without knowing the running program")
	}
	p, err := newUninstallPlan(exe, store, os.ReadFile)
	if err != nil {
		t.Fatal(err)
	}
	if p.program != exe || p.store != store || !slices.Equal(p.targets, []string{exe, store}) {
		t.Fatalf("plan %+v", p)
	}
}

func TestUninstallRefusesABuild(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	rc, out := runCLI("uninstall", "-y")
	if rc == 0 || !regexp.MustCompile(`INVALID_ARGUMENT.*not one`).Match(out) {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
}

// install.sh records the program where line uninstall looks for it.
func TestInstallScriptRecordsTheProgram(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`/` + regexp.QuoteMeta(installMarker) + `"`).Match(b) {
		t.Fatalf("install.sh does not write %s", installMarker)
	}
}
