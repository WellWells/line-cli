package line

import (
	"path/filepath"
	"testing"
)

func TestDefaultOutputDirsAreUnderLocalAppData(t *testing.T) {
	la := t.TempDir()
	t.Setenv("LOCALAPPDATA", la)
	if got, want := DefaultMediaDir(), filepath.Join(la, "linecli", "media"); got != want {
		t.Errorf("DefaultMediaDir = %q, want %q", got, want)
	}
	if got, want := DefaultDownloadDir(), filepath.Join(la, "linecli", "downloads"); got != want {
		t.Errorf("DefaultDownloadDir = %q, want %q", got, want)
	}
}
