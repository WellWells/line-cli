//go:build !windows

package cli

import "testing"

func TestInstallCommand(t *testing.T) {
	plain := "curl -fsSL https://github.com/" + updateRepo + "/releases/latest/download/install.sh | sh"
	dir := "/Users/a/.local/bin"
	for _, c := range []struct{ exe, want string }{
		{dir + "/line", plain},
		{"/repo/linecli", plain},
		{"/opt/tools/line", "curl -fsSL https://github.com/" + updateRepo + "/releases/latest/download/install.sh | LINECLI_INSTALL_DIR='/opt/tools' sh"},
		{"/Users/a/It's here/line", "curl -fsSL https://github.com/" + updateRepo + "/releases/latest/download/install.sh | LINECLI_INSTALL_DIR=" + `'/Users/a/It'\''s here'` + " sh"},
	} {
		if got := installCommand(c.exe, dir); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.exe, got, c.want)
		}
	}
}
