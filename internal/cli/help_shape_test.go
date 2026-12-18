package cli

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// A detail is "Label: text": a short capitalized label, then sentences.
var detailShape = regexp.MustCompile(`^[A-Z][A-Za-z_-]*( [A-Za-z_-]+){0,3}: \S`)

func TestHelpDetailsHaveLabels(t *testing.T) {
	for _, e := range []string{"full", "open"} {
		useEdition(t, e)
		for _, c := range helpDoc().Commands {
			seen := map[string]bool{}
			for _, d := range c.Details {
				if !detailShape.MatchString(d) {
					t.Errorf("%s (%s): detail is not \"Label: text\": %.60s", c.Name, e, d)
					continue
				}
				label, _, _ := strings.Cut(d, ": ")
				if seen[label] {
					t.Errorf("%s (%s): two details are labelled %q", c.Name, e, label)
				}
				seen[label] = true
			}
			if c.Summary == "" {
				t.Errorf("%s (%s): no summary", c.Name, e)
			}
		}
	}
}

// One command's help says how --since and --until read a time, so an agent
// that asks for one command need not load the full help for it.
func TestCommandHelpGivesTimeFormat(t *testing.T) {
	for cmd, want := range map[string]bool{"read": true, "search": true, "stats": true, "chats": false, "status": false} {
		code, out := runCLI("help", cmd, "--json")
		var h cmdHelp
		if code != 0 || json.Unmarshal(out, &h) != nil {
			t.Fatalf("help %s --json: rc=%d out=%.80s", cmd, code, out)
		}
		if got := h.TimeFormat != ""; got != want {
			t.Errorf("help %s --json: time_format present %v, want %v", cmd, got, want)
		}
	}
}

func TestCommandHelpNotesWhatAnOpenBuildLacks(t *testing.T) {
	useEdition(t, "open")
	for cmd, want := range map[string]string{"send": "not available in this open build", "download": "not available in this open build", "read": "only what LINE for PC has stored", "chats": ""} {
		if got := openCommandNote(cmd); (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("open build note of %s: %q, want it to contain %q", cmd, got, want)
		}
	}
	useEdition(t, "full")
	for _, cmd := range []string{"send", "read"} {
		if got := openCommandNote(cmd); got != "" {
			t.Errorf("full build has a note on %s: %q", cmd, got)
		}
	}
}

// The footer of a command's help for people names only the global flags that
// change what that command prints.
func TestHumanHelpFooterFitsTheCommand(t *testing.T) {
	footer := func(cmd string) string {
		var b bytes.Buffer
		if !printCommandHelp(&b, langEN, cmd) {
			t.Fatalf("no help for %s", cmd)
		}
		for _, l := range strings.Split(b.String(), "\n") {
			if strings.HasPrefix(l, "Global flags:") {
				return l
			}
		}
		return ""
	}
	for cmd, check := range map[string]struct{ has, lacks []string }{
		"read":     {has: []string{"--text", "--ids", "--out FILE"}},
		"watch":    {has: []string{"--text"}, lacks: []string{"--out", "--jsonl", "--compact"}},
		"preview":  {has: []string{"--ids"}, lacks: []string{"--out FILE"}},
		"download": {lacks: []string{"--out FILE"}},
		"chats":    {has: []string{"--out FILE"}, lacks: []string{"--ids"}},
		"status":   {has: []string{"--compact"}, lacks: []string{"--text"}},
	} {
		got := footer(cmd)
		for _, f := range check.has {
			if !strings.Contains(got, f) {
				t.Errorf("%s: footer %q lacks %s", cmd, got, f)
			}
		}
		for _, f := range check.lacks {
			if strings.Contains(got, f) {
				t.Errorf("%s: footer %q names %s", cmd, got, f)
			}
		}
	}
	if got := footer("version"); got != "" {
		t.Errorf("version prints no data, but its footer is %q", got)
	}
	if edition != "open" {
		if got := footer("chats"); !strings.Contains(got, "--account ACCOUNT (or all)") {
			t.Errorf("chats takes --account all: %q", got)
		}
		if got := footer("read"); !strings.Contains(got, "--account ACCOUNT") || strings.Contains(got, "or all") {
			t.Errorf("read takes one account: %q", got)
		}
	}
}

// What agents must not get wrong after a failed or uncertain write.
func TestHelpWriteRecovery(t *testing.T) {
	doc := helpDoc()
	errs := strings.Join(doc.ErrorDocs, "\n")
	for _, want := range []string{
		"SEND_UNCERTAIN: the outcome of a write is unknown: do not retry yet",
		"never repeat a step that succeeded",
		"--allow-duplicate exists only on the writes that refuse a repeat",
		"can mark it as read",
	} {
		if !strings.Contains(errs, want) {
			t.Errorf("errors lack %q", want)
		}
	}
	if len(doc.Cannot) == 0 {
		t.Error("help does not say what line-cli cannot do")
	}
	if edition == "open" {
		return
	}
	safety := strings.Join(doc.Safety, "\n")
	for _, want := range []string{"Signing in and out belongs to the user", "password or PIN", "An approval covers that one preview"} {
		if !strings.Contains(safety, want) {
			t.Errorf("safety lacks %q", want)
		}
	}
	if !strings.Contains(strings.Join(doc.Cannot, "\n"), "Editing a sent message") {
		t.Errorf("not_possible: %v", doc.Cannot)
	}
	// Every write of these commands says how to check an unknown outcome.
	for _, c := range doc.Commands {
		switch c.Name {
		case "forward", "mark-read", "groups", "friend", "announcements":
			if text := c.text(); !strings.Contains(text, "After a failure: ") || !strings.Contains(text, "SEND_UNCERTAIN") || !strings.Contains(text, "--dry-run") {
				t.Errorf("%s: help lacks the preview rule or what to do after a failure", c.Name)
			}
		}
	}
}
