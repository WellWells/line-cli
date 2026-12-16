package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/WellWells/line-cli/internal/line"
)

func TestFormatCheckedBeforeOutPath(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing", "hits.json")
	for _, args := range [][]string{
		{"--out", missing, "search", "x", "--human", "--json"},
		{"search", "x", "--out", missing, "--human", "--json"},
		{"search", "x", "--human", "--json", "--out", missing},
	} {
		outWantInvalid(t, args, "cannot be combined")
	}
	outWantInvalid(t, []string{"read", "x", "--out", missing, "--fields", "absent"}, "no field")
	outOnlyFiles(t, dir)
}

func TestLeadingOutWaitsForCommandFormats(t *testing.T) {
	dir := t.TempDir()
	rc := outWithActive(t)
	t.Cleanup(rc.dropOut)
	args := []string{"--out", filepath.Join(dir, "hits.json"), "search", "x", "--human", "--json"}
	n, err := rc.leadingFlags(args)
	if n != 2 || err != nil {
		t.Fatalf("leading flags: consumed %d, err=%v", n, err)
	}
	outOnlyFiles(t, dir)
	if err := parseArgs(newFlags("search"), args[n+1:]); err == nil || !strings.Contains(err.Error(), "cannot be combined") {
		t.Fatalf("conflicting formats: %v", err)
	}
	outOnlyFiles(t, dir)
}

func TestOutForCommandHelp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "search.json")
	for _, args := range [][]string{
		{"--out", path, "search", "-h", "--json"},
		{"search", "--help", "--json", "--out", path},
	} {
		code, out, _ := runPlain(args...)
		var sum outSummary
		if code != 0 || json.Unmarshal([]byte(out), &sum) != nil || sum.SavedAs != path || sum.Count != 1 {
			t.Fatalf("%v: rc=%d stdout=%s", args, code, out)
		}
		data, err := os.ReadFile(path)
		var command cmdDoc
		if err != nil || json.Unmarshal(data, &command) != nil || command.Name != "search" || len(data) != sum.Bytes {
			t.Fatalf("%v: saved help=%s err=%v", args, data, err)
		}
	}
	missing := filepath.Join(dir, "missing", "search.json")
	outWantInvalid(t, []string{"--out", missing, "search", "-h"}, "no such folder")
	outWantInvalid(t, []string{"help", "search", "--out", missing}, "no such folder")
	// As with other invalid command flags, -h still shows help on stdout.
	code, out, _ := runPlain("search", "-h", "--json", "--out", missing)
	var command cmdDoc
	if code != 0 || json.Unmarshal([]byte(out), &command) != nil || command.Name != "search" {
		t.Fatalf("command help with an invalid trailing --out: rc=%d stdout=%s", code, out)
	}
}

func TestHumanStatusReportsObservedProcessAndHistory(t *testing.T) {
	old := getStatus
	t.Cleanup(func() { getStatus = old })
	st := &line.Status{
		DBPath:     filepath.Join("synthetic", "history.db"),
		Note:       "History is stored by this native login. Could not check whether the desktop app is running.",
		StaleChats: &line.StaleChats{Count: 2},
	}
	getStatus = func() (*line.Status, error) { return st, nil }
	stubKnownAccounts(t, nil)
	for _, tc := range []struct {
		lang, detected, count, advice string
	}{
		{"en", "not detected", "2 chats", "open them in LINE"},
		{"zh-TW", "未偵測到", "2 個", "在 LINE 打開"},
	} {
		t.Setenv("LINECLI_LANG", tc.lang)
		code, out, _ := runPlain("status", "--human")
		// The desktop LINE row is shown on Windows only.
		if strings.Contains(out, tc.detected) != (runtime.GOOS == "windows") {
			t.Errorf("%s: desktop LINE row on %s: %s", tc.lang, runtime.GOOS, out)
		}
		if code != 0 || !strings.Contains(out, tc.count) ||
			!strings.Contains(out, st.DBPath) || !strings.Contains(out, st.Note) || strings.Contains(out, tc.advice) {
			t.Errorf("%s: rc=%d status=%s", tc.lang, code, out)
		}
	}
}
