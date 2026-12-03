package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/WellWells/line-cli/internal/line"
)

// Synthetic rows only: fake chat ids, mids, names and texts. Two different
// people are both called "Ho", one message id has 18 digits, and the texts
// carry line breaks, tabs and terminal control characters.
const (
	fmtGroup  = "c0000000000000000000000000000000f"
	fmtGroup2 = "c0000000000000000000000000000000e"
	fmtHoA    = "u0000000000000000000000000000000a"
	fmtHoB    = "u0000000000000000000000000000000b"
	fmtMe     = "u0000000000000000000000000000000c"
	fmtLongID = "730415926535897019"
	fmtDay1   = int64(1700000000000) // the messages of day 1 lie within a minute of it
	fmtDay2   = fmtDay1 + 86400000
)

var fmtScript = `
INSERT INTO _chat (_id, _midType, _lastUpdatedTime, _unreadCount, _status) VALUES ('` + fmtGroup + `', 2, ` + itoa(fmtDay2) + `, 0, 0), ('` + fmtGroup2 + `', 2, ` + itoa(fmtDay1) + `, 0, 0);
INSERT INTO _groupChat (_type, _chatMid, _chatName, _status) VALUES (0, '` + fmtGroup + `', 'Study Club', 0), (0, '` + fmtGroup2 + `', 'Hike' || char(10) || 'Team', 0);
INSERT INTO _contact (_mid, _type, _status, _displayName, _displayNameOverridden) VALUES ('` + fmtHoA + `', 0, 1, 'Ho', ''), ('` + fmtHoB + `', 0, 1, 'Ho', '');
INSERT INTO _profile (_mid, _displayName) VALUES ('` + fmtMe + `', 'Xia');
INSERT INTO _message (_id, _chatId, _from, _toType, _createdTime, _text, _contentType, _type, _status, _attribute) VALUES
 ('` + fmtLongID + `', '` + fmtGroup + `', '` + fmtHoA + `', 2, ` + itoa(fmtDay1) + `, 'meeting agenda' || char(10) || 'item two' || char(9) || 'budget', 0, 1, 1, 0),
 ('730415926535897020', '` + fmtGroup + `', '` + fmtHoB + `', 2, ` + itoa(fmtDay1+60000) + `, 'meeting' || char(27) || '[31m red', 0, 1, 1, 0),
 ('730415926535897021', '` + fmtGroup + `', '` + fmtMe + `', 2, ` + itoa(fmtDay2) + `, 'meeting notes attached', 0, 1, 1, 0),
 ('730415926535897022', '` + fmtGroup2 + `', '` + fmtHoA + `', 2, ` + itoa(fmtDay1+30000) + `, 'meeting at the trail', 0, 1, 1, 0);
`

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// runPlain runs line-cli as a person or an agent would, without the --ids
// that runCLI adds.
func runPlain(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func localClock(ms int64) (string, string) {
	t := time.UnixMilli(ms).Local()
	return t.Format("2006-01-02"), t.Format("15:04")
}

// -h and --help ask for help and run nothing; --human is a format, not help.
func TestHelpFlagsAreNotHuman(t *testing.T) {
	t.Setenv("LINECLI_LANG", "en")
	useSyntheticDB(t, fmtScript)
	for _, args := range [][]string{{"search", "-h"}, {"search", "--help"}, {"help", "search"}, {"search", "meeting", "-h"}} {
		code, out, _ := runPlain(args...)
		if code != 0 || json.Valid([]byte(out)) || !strings.HasPrefix(out, "Usage:\n  line search") {
			t.Fatalf("%v: rc=%d out=%.120s", args, code, out)
		}
		for _, want := range []string{"--human", "--json", "--fields LIST", "chat_name"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: short help lacks %q", args, want)
			}
		}
	}
	code, out, _ := runPlain("search", "--help", "--json")
	var doc struct {
		Name    string   `json:"name"`
		Flags   []string `json:"flags"`
		Formats []string `json:"formats"`
		Fields  []string `json:"fields"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &doc) != nil || doc.Name != "search" {
		t.Fatalf("search --help --json: rc=%d out=%.120s", code, out)
	}
	if !reflect.DeepEqual(doc.Formats, []string{"json", "jsonl", "text", "human"}) || !strings.Contains(strings.Join(doc.Fields, ","), "chat_name,chat_type,id,type,sender") {
		t.Errorf("search --help --json: formats %v fields %v", doc.Formats, doc.Fields)
	}
	code, out, _ = runPlain("search", "meeting", "--human", "--chat", "Study Club")
	if code != 0 || strings.Contains(out, "Usage:") || !strings.Contains(out, "meeting notes attached") {
		t.Errorf("--human ran help or nothing: rc=%d out=%s", code, out)
	}
	// -h as a flag value is that value, not a request for help.
	code, out, _ = runPlain("search", "--chat", "-h", "x")
	if code != 1 || !strings.Contains(out, "CHAT_NOT_FOUND") {
		t.Errorf("--chat -h: rc=%d out=%s", code, out)
	}
	// After -- it is search text.
	code, out, _ = runPlain("search", "--chat", "Study Club", "--", "-h")
	if code != 0 || out != "[]\n" {
		t.Errorf("search -- -h: rc=%d out=%s", code, out)
	}
}

// --json picks the JSON the data commands already print; without a flag the
// output is unchanged.
func TestJSONFlagSelectsExistingJSON(t *testing.T) {
	useSyntheticDB(t, fmtScript)
	for _, args := range [][]string{
		{"chats"}, {"contacts"}, {"members", fmtGroup}, {"read", fmtGroup}, {"search", "meeting"},
		{"search", "meeting", "--jsonl"}, {"stats", fmtGroup}, {"find-file"}, {"unread", "--offline"},
	} {
		code, plain, _ := runPlain(args...)
		jcode, withJSON, _ := runPlain(append(args, "--json")...)
		if code != 0 || jcode != 0 || plain != withJSON {
			t.Errorf("%v --json: rc=%d/%d\n%s\n%s", args, code, jcode, plain, withJSON)
		}
	}
	for _, args := range [][]string{
		{"read", fmtGroup, "--json", "--text"},
		{"read", fmtGroup, "--human", "--text"},
		{"read", fmtGroup, "--human", "--json"},
		{"search", "x", "--human", "--jsonl"},
		{"search", "x", "--fields", "id", "--text"},
		{"search", "x", "--fields", "id", "--human"},
		{"search", "x", "--fields", "nope"},
		{"search", "x", "--fields", ""},
		{"search", "x", "--fields", "id,id"},
		{"read", fmtGroup, "--fields", "chat_name"}, // a search field, not a read one
		{"chats", "--human"},                        // not implemented there
		{"version", "--json"},
		{"watch", "--human"},
	} {
		code, out, _ := runPlain(args...)
		var e errorOutput
		if code != 1 || json.Unmarshal([]byte(out), &e) != nil || e.Error != "INVALID_ARGUMENT" {
			t.Errorf("%v: rc=%d out=%s", args, code, out)
		}
	}
}

// Refused formats are refused before the database is opened or a file written.
func TestFormatConflictsBeforeWork(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	old := openDB
	openDB = func(func(string), bool) (*line.DB, error) { t.Fatal("opened the database"); return nil, nil }
	t.Cleanup(func() { openDB = old })
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	for _, args := range [][]string{
		{"search", "x", "--human", "--json", "--out", path},
		{"read", "x", "--fields", "bogus", "--out", path},
		{"status", "--human", "--compact"},
	} {
		code, out, _ := runPlain(args...)
		if code != 1 || !strings.Contains(out, "INVALID_ARGUMENT") {
			t.Errorf("%v: rc=%d out=%s", args, code, out)
		}
	}
	outOnlyFiles(t, dir)
}

func TestFieldsSelection(t *testing.T) {
	useSyntheticDB(t, fmtScript)
	code, out, _ := runPlain("search", "meeting", "--chat", fmtGroup, "--order", "asc", "--fields", "id, sent_at,sender,content")
	var rows []map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != 3 {
		t.Fatalf("rc=%d out=%s", code, out)
	}
	// Requested order, string ids, nothing else.
	if !strings.HasPrefix(out, `[{"id":"`+fmtLongID+`","sent_at":"`) {
		t.Errorf("order or id type: %s", out)
	}
	for _, r := range rows {
		if len(r) != 4 {
			t.Errorf("row has %d fields: %v", len(r), r)
		}
	}
	if rows[0]["content"] != "meeting agenda\nitem two\tbudget" {
		t.Errorf("content changed: %q", rows[0]["content"])
	}
	// Optional fields stay omitted where they were.
	code, out, _ = runPlain("search", "meeting", "--chat", fmtGroup, "--order", "asc", "--fields", "sender,from_me")
	if code != 0 || out != `[{"sender":"Ho"},{"sender":"Ho"},{"sender":"Xia","from_me":true}]`+"\n" {
		t.Errorf("from_me: rc=%d %s", code, out)
	}
	// An explicitly chosen sender_id is given on every row, not only shared names.
	code, out, _ = runPlain("read", fmtGroup, "--fields", "sender,sender_id")
	if code != 0 || out != `[{"sender":"Ho","sender_id":"`+fmtHoA+`"},{"sender":"Ho","sender_id":"`+fmtHoB+`"},{"sender":"Xia","sender_id":"`+fmtMe+`"}]`+"\n" {
		t.Errorf("read sender_id: rc=%d %s", code, out)
	}
	// read leaves message ids out by default; asking for id gives them.
	code, out, _ = runPlain("read", fmtGroup, "--fields", "id")
	if code != 0 || out != `[{"id":"`+fmtLongID+`"},{"id":"730415926535897020"},{"id":"730415926535897021"}]`+"\n" {
		t.Errorf("read id: rc=%d %s", code, out)
	}
	// Without --fields, read keeps its rules: no ids, sender_id only for the shared name.
	code, out, _ = runPlain("read", fmtGroup)
	if code != 0 || strings.Contains(out, `"id"`) || strings.Count(out, `"sender_id"`) != 2 {
		t.Errorf("read default changed: %s", out)
	}
	// Empty results stay [] and zero JSONL lines.
	for args, want := range map[string]string{"--json": "[]\n", "--jsonl": ""} {
		code, out, _ = runPlain("search", "nothing-matches", "--fields", "id", args)
		if code != 0 || out != want {
			t.Errorf("empty %s: rc=%d %q", args, code, out)
		}
	}
	code, out, _ = runPlain("search", "meeting", "--fields", "chat_name,id", "--jsonl", "--order", "asc")
	if lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n"); code != 0 || len(lines) != 4 || lines[0] != `{"chat_name":"Study Club","id":"`+fmtLongID+`"}` {
		t.Errorf("jsonl: rc=%d %s", code, out)
	}
	for cmd, args := range map[string][]string{
		"chats":    {"chats", "--fields", "chat_id,name"},
		"contacts": {"contacts", "--fields", "contact_id,display_name"},
		"members":  {"members", fmtGroup, "--fields", "name,message_count"},
	} {
		code, out, _ = runPlain(args...)
		var rows []map[string]any
		if code != 0 || json.Unmarshal([]byte(out), &rows) != nil || len(rows) == 0 || len(rows[0]) != 2 {
			t.Errorf("%s: rc=%d %s", cmd, code, out)
		}
	}
	// --out keeps its summary on stdout; the file has the selected fields.
	dir := t.TempDir()
	path := filepath.Join(dir, "hits.jsonl")
	code, out, _ = runPlain("search", "meeting", "--fields", "id", "--jsonl", "--out", path)
	var sum outSummary
	if code != 0 || json.Unmarshal([]byte(out), &sum) != nil || sum.SavedAs != path || sum.Count != 4 {
		t.Fatalf("--out: rc=%d %s", code, out)
	}
	if b, _ := os.ReadFile(path); strings.Count(string(b), "\n") != 4 || !strings.HasPrefix(string(b), `{"id":"`) {
		t.Errorf("--out file: %s", b)
	}
	// Errors keep their own shape.
	code, out, _ = runPlain("read", "no such chat", "--fields", "id")
	var e errorOutput
	if code != 1 || json.Unmarshal([]byte(out), &e) != nil || e.Error != "CHAT_NOT_FOUND" {
		t.Errorf("error shape: rc=%d %s", code, out)
	}
}

func TestHumanSearchAndRead(t *testing.T) {
	useSyntheticDB(t, fmtScript)
	day1, t1 := localClock(fmtDay1)
	day2, _ := localClock(fmtDay2)
	for _, lang := range []string{"en", "zh-TW"} {
		t.Setenv("LINECLI_LANG", lang)
		code, out, errs := runPlain("search", "meeting", "--human", "--order", "asc")
		if code != 0 || json.Valid([]byte(out)) {
			t.Fatalf("%s: rc=%d %s %s", lang, code, out, errs)
		}
		// Chat name, date, time, sender, text; no long ids.
		for _, want := range []string{"Study Club", day1, day2, t1, "meeting agenda", "Ho", "meeting notes attached"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: lacks %q:\n%s", lang, want, out)
			}
		}
		if strings.Contains(out, fmtLongID) || strings.Contains(out, fmtGroup) {
			t.Errorf("%s: long ids shown:\n%s", lang, out)
		}
		// The two people named Ho are told apart; your own message is marked.
		me := map[string]string{"en": "Me (Xia)", "zh-TW": "我（Xia）"}[lang]
		if !strings.Contains(out, me) || !strings.Contains(out, "Ho (…000a)") || !strings.Contains(out, "Ho (…000b)") {
			t.Errorf("%s: senders:\n%s", lang, out)
		}
		// No raw control characters; a line break in a text is indented so
		// the next result still starts a line of its own.
		if strings.ContainsAny(out, "\x1b\t\r") {
			t.Errorf("%s: control characters reach the terminal: %q", lang, out)
		}
		if !strings.Contains(out, "\n "+strings.Repeat(" ", 6)) || strings.Contains(out, "\nitem two") {
			t.Errorf("%s: continuation line not indented: %q", lang, out)
		}
		// Results keep their order across chats: Study Club, Hike, Study Club.
		i1, i2 := strings.Index(out, "meeting agenda"), strings.Index(out, "trail")
		i3 := strings.Index(out, "notes attached")
		if !(i1 < i2 && i2 < i3) {
			t.Errorf("%s: order changed:\n%s", lang, out)
		}
		if strings.Contains(out, "Hike\nTeam") {
			t.Errorf("%s: a chat name broke the line:\n%s", lang, out)
		}
		code, out, _ = runPlain("search", "nothing-matches", "--human")
		if code != 0 || strings.TrimSpace(out) == "" {
			t.Errorf("%s: empty search: rc=%d %q", lang, code, out)
		}
		code, out, _ = runPlain("read", fmtGroup, "--human")
		if code != 0 || !strings.Contains(out, "Study Club") || !strings.Contains(out, day2) || strings.Contains(out, fmtLongID) {
			t.Errorf("%s: read: rc=%d\n%s", lang, code, out)
		}
		code, out, _ = runPlain("read", fmtGroup, "--human", "--since", "2000-01-01", "--until", "2000-01-02")
		if code != 0 || strings.TrimSpace(out) == "" {
			t.Errorf("%s: empty read: rc=%d %q", lang, code, out)
		}
	}
	// --ids shows them on request.
	t.Setenv("LINECLI_LANG", "en")
	if _, out, _ := runPlain("search", "meeting", "--human", "--ids"); !strings.Contains(out, fmtLongID) {
		t.Errorf("--human --ids: %s", out)
	}
}

func TestExplicitJSONForDataOperations(t *testing.T) {
	// With no group/target the handlers stop before any network or account access.
	// An output flag should not change their argument validation.
	for _, cmd := range []string{"notes", "albums", "polls", "send", "react", "unsend"} {
		if commands[cmd] == nil {
			continue // not in the open edition
		}
		code, plain, _ := runPlain(cmd)
		gotCode, got, _ := runPlain(cmd, "--json")
		if code != 1 || gotCode != code || got != plain {
			t.Errorf("%s --json: want the same missing-argument error, got %d %s", cmd, gotCode, got)
		}
	}
	for _, cmd := range []string{"accounts", "sync", "init", "login", "logout", "switch", "update", "uninstall", "skill", "watch"} {
		if commands[cmd] == nil {
			continue // not in the open edition
		}
		code, got, _ := runPlain(cmd, "--text", "--json")
		if code != 1 || !strings.Contains(got, "--json and --text") {
			t.Errorf("%s: expected a format conflict before any operation, got %d %s", cmd, code, got)
		}
	}
	if code, got, _ := runPlain("skill", "--json"); code != 1 || !strings.Contains(got, "Markdown") {
		t.Errorf("bare skill must explain its document format, got %d %s", code, got)
	}
}

func TestShortFormatHelpAnswersTheSpecificCommand(t *testing.T) {
	t.Setenv("LINECLI_LANG", "en")
	for cmd, expected := range map[string]string{"status": "how current", "unread": "unread counts", "search": "chat", "read": "sender"} {
		_, out, _ := runPlain(cmd, "-h")
		for _, row := range strings.Split(out, "\n") {
			if strings.HasPrefix(strings.TrimSpace(row), "--human") && !strings.Contains(row, expected) {
				t.Errorf("%s --human description: wanted %q in %q", cmd, expected, row)
			}
		}
	}
	_, short, _ := runPlain("search", "-h")
	if strings.Contains(short, "link_previews, album") {
		t.Error("short help repeats the full schema already available through JSON help")
	}
}

// --text and the default JSON stay as they were.
func TestTextUnchangedByNewFlags(t *testing.T) {
	useSyntheticDB(t, fmtScript)
	_, out, _ := runPlain("search", "meeting", "--chat", fmtGroup, "--order", "asc", "--text")
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 3 || len(strings.Split(lines[0], "\t")) != 7 || !strings.HasSuffix(lines[0], `meeting agenda\nitem two\tbudget`) || !strings.HasSuffix(lines[1], `meeting\x1b[31m red`) {
		t.Errorf("--text: %q", out)
	}
}
