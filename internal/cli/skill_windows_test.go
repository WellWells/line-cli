package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	linecli "github.com/WellWells/line-cli"
)

// mklink makes a junction the way people and npx skills do, with cmd's mklink:
// line-cli itself never makes one.
func mklink(t *testing.T, link, target string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Fatalf("mklink /J %s %s: %v %s", link, target, err, out)
	}
}

// Junctions from the release that made them, or from npx skills, become real
// copies; what they pointed to is left as it was.
func TestSkillReplacesLinks(t *testing.T) {
	home := skillHome(t, ".claude", `.gemini\config`)
	shared := filepath.Join(home, ".agents", "skills", "line-cli")
	claude := filepath.Join(home, ".claude", "skills", "line-cli")
	agy := filepath.Join(home, ".gemini", "config", "skills", "line-cli")
	if _, err := writeSkillFile(shared); err != nil {
		t.Fatal(err)
	}
	mklink(t, claude, shared)
	// A link to somewhere else, such as a clone of the repo.
	repo := filepath.Join(home, "src", "line-cli", "skills", "line-cli")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "SKILL.md"), []byte("---\nname: line-cli\n---\nfrom the repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mklink(t, agy, repo)

	got := runSkill(t, "install")
	wantStatuses(t, "install", got, map[string]string{sharedID: "unchanged", "claude-code": "updated", "antigravity": "updated"})
	for _, d := range []string{claude, agy} {
		if linkTarget(d) != "" || readSkill(t, filepath.Join(d, "SKILL.md")) != linecli.Skill {
			t.Errorf("%s is still a link, or lacks the skill", d)
		}
	}
	if readSkill(t, filepath.Join(shared, "SKILL.md")) != linecli.Skill || readSkill(t, filepath.Join(repo, "SKILL.md")) != "---\nname: line-cli\n---\nfrom the repo\n" {
		t.Error("replacing a link changed what it pointed to")
	}

	// uninstall removes a link, never what it points to.
	if err := os.RemoveAll(claude); err != nil {
		t.Fatal(err)
	}
	mklink(t, claude, repo)
	got = runSkill(t, "uninstall")
	if got["claude-code"].Status != "removed" {
		t.Errorf("uninstall a link: %+v", got["claude-code"])
	}
	if _, err := os.Lstat(claude); !os.IsNotExist(err) {
		t.Error("uninstall left the link")
	}
	if readSkill(t, filepath.Join(repo, "SKILL.md")) == "" {
		t.Error("uninstall removed what the link pointed to")
	}
}

// lockSkill makes the skill file at p read-only, which Windows keeps a rename
// from replacing. It returns the undo.
func lockSkill(t *testing.T, p string) func() {
	t.Helper()
	if err := os.Chmod(p, 0o444); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Chmod(p, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// holdSkill opens the skill file at p the way another program does, sharing
// reading and writing but not deleting. It returns the release.
func holdSkill(t *testing.T, p string) func() {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	return func() { f.Close() }
}
