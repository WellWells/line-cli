package cli

import (
	"bytes"
	"strings"
	"testing"
)

// privateMentions are what the open edition's help must not say, in English
// or Chinese, since it has none of those commands.
var privateMentions = []string{
	"line login", "line logout", "line accounts", "line switch", "line sync", "line polls",
	"--account", "native login", "own sign-in", "signed in as itself", "polls",
	"登入", "登出", "帳號切換", "投票",
}

func TestOpenEditionHasNoSignInOrAccounts(t *testing.T) {
	for _, cmd := range officialOnly {
		code, out := runCLI(cmd)
		if code == 0 || !strings.Contains(string(out), "unknown command") {
			t.Errorf("line %s: exit %d: %s", cmd, code, out)
		}
		if code, _ := runCLI("help", cmd); code == 0 {
			t.Errorf("line help %s is documented", cmd)
		}
	}
	// version reads nothing, so a test that fails here shows no chat.
	if code, out := runCLI("version", "--account", "1"); code == 0 || !strings.Contains(string(out), "account") {
		t.Errorf("version --account: exit %d: %s", code, out)
	}
	if code, out := runCLI("--account", "1", "version"); code == 0 {
		t.Errorf("a leading --account was taken: %s", out)
	}
}

func TestOpenEditionHelpSaysNothingOfSignInOrAccounts(t *testing.T) {
	texts := map[string]string{}
	_, js := runCLI("help", "--json")
	texts["help --json"] = string(js)
	for l, ln := range map[lang]string{langEN: "en", langZhTW: "zh-TW"} {
		var b bytes.Buffer
		printOverview(&b, l)
		texts["overview "+ln] = b.String()
		for name := range commands {
			var c bytes.Buffer
			printCommandHelp(&c, l, name)
			texts["help "+name+" "+ln] = c.String()
		}
	}
	for where, text := range texts {
		low := strings.ToLower(text)
		for _, m := range privateMentions {
			if i := strings.Index(low, strings.ToLower(m)); i >= 0 {
				t.Errorf("%s mentions %q: …%s…", where, m, text[max(0, i-60):min(len(text), i+60)])
			}
		}
	}
}
