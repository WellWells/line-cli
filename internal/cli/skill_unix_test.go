//go:build !windows

package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// lockSkill keeps the skill file at p from being written or replaced: its
// folder is made read-only. It returns the undo.
func lockSkill(t *testing.T, p string) func() {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root writes into read-only folders")
	}
	dir := filepath.Dir(p)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	undo := func() { os.Chmod(dir, 0o755) }
	t.Cleanup(undo) // the temporary folder must be removable
	return undo
}

// holdSkill keeps the skill file at p from being removed, as lockSkill does.
func holdSkill(t *testing.T, p string) func() {
	t.Helper()
	return lockSkill(t, p)
}
