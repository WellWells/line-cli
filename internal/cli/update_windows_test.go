package cli

import "testing"

func TestInstallCommand(t *testing.T) {
	plain := "irm https://github.com/" + updateRepo + "/releases/latest/download/install.ps1 | iex"
	store := `C:\Users\a\AppData\Local\linecli`
	for _, c := range []struct{ exe, want string }{
		{store + `\bin\linecli.exe`, plain},
		{`c:\users\a\appdata\local\LINECLI\BIN\linecli.exe`, plain},
		{`C:\repo\linecli.exe`, plain},
		{`D:\Tools\line\bin\linecli.exe`, `$env:LINECLI_INSTALL_DIR='D:\Tools\line'; ` + plain},
		{`D:\It's\bin\linecli.exe`, `$env:LINECLI_INSTALL_DIR='D:\It''s'; ` + plain},
	} {
		if got := installCommand(c.exe, store); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.exe, got, c.want)
		}
	}
}
