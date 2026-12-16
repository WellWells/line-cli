package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/WellWells/line-cli/internal/line"
)

// Synthetic unread chats and status only; nothing here reads LINE.

func humanRC(ids bool) (*runCtx, *bytes.Buffer) {
	var b bytes.Buffer
	return &runCtx{out: &b, stdout: &b, err: &bytes.Buffer{}, human: true, ids: ids}, &b
}

func text(s string) *string { return &s }

func syntheticUnread() []line.UnreadChat {
	return []line.UnreadChat{
		{ChatID: "c00000000000000000000000000000001", Name: "讀書會", Type: "group", UnreadCount: 18, AvailableCount: 12, MissingCount: 6,
			Boundary: "first_unread", Stale: true, LastActivityAt: "2026-11-06T08:00:00+08:00", NewestStoredAt: "2026-11-05T23:59:00+08:00", Muted: true,
			Messages: []line.Message{
				{Type: "text", Sender: "阿禾", SenderID: "u0000000000000000000000000000000a", Content: text("第一行\n第二行"), SentAt: "2026-11-05T23:58:00+08:00"},
				{Type: "image", Sender: "阿禾", SenderID: "u0000000000000000000000000000000b", SentAt: "2026-11-05T23:59:00+08:00"},
				{Type: "text", Sender: "小夏", Content: text("\x1b]0;title\x07收到\u202e"), SentAt: "2026-11-06T00:01:00+08:00", FromMe: true, Forwarded: true},
			}},
		{ChatID: "u00000000000000000000000000000002", Name: "Amy", Type: "personal", UnreadCount: 2, Boundary: "none"},
	}
}

func TestHumanUnread(t *testing.T) {
	for _, c := range []struct {
		lang  string
		wants []string
	}{
		{"zh-TW", []string{"2 個聊天室有未讀訊息", "讀書會（群組，已關閉通知）", "未讀 18 則，可列出 12 則，這次列出 3 則", "有 6 則未讀無法列出",
			"可能不完整", "2026-11-05（UTC+08:00）", "2026-11-06（UTC+08:00）", "阿禾 (…000a)", "阿禾 (…000b)", "我（小夏）", "［轉傳］", "［圖片］",
			"Amy（個人）", "未讀 2 則，這次列出 0 則", "LINE 沒有這個聊天室的已讀位置"}},
		{"en", []string{"Unread messages in 2 chats", "讀書會 (group, muted)", "18 unread, 12 can be listed, 3 shown", "6 unread cannot be listed",
			"may be incomplete", "Me (小夏)", "[forwarded]", "[image]", "Amy (1:1)", "2 unread, 0 shown", "no read position"}},
	} {
		t.Setenv("LINECLI_LANG", c.lang)
		rc, b := humanRC(false)
		if code := rc.emitUnread(syntheticUnread()); code != 0 {
			t.Fatalf("%s: rc=%d", c.lang, code)
		}
		out := b.String()
		for _, w := range c.wants {
			if !strings.Contains(out, w) {
				t.Errorf("%s: lacks %q:\n%s", c.lang, w, out)
			}
		}
		if strings.ContainsAny(out, "\x1b\x07\u202e\t") || !strings.Contains(out, `\x1b]0;title\x07收到\u202e`) {
			t.Errorf("%s: control characters not escaped: %q", c.lang, out)
		}
		// The second line of a message stays under its text, not at a row's start.
		for _, ln := range strings.Split(out, "\n") {
			if strings.HasSuffix(ln, "第二行") && !strings.HasPrefix(ln, "         ") {
				t.Errorf("%s: continuation %q not indented", c.lang, ln)
			}
		}
		if strings.Contains(out, "c00000000000000000000000000000001") {
			t.Errorf("%s: chat id shown without --ids", c.lang)
		}
	}
	for lang, want := range map[string]string{"en": "No unread messages.\n", "zh-TW": "沒有未讀訊息。\n"} {
		t.Setenv("LINECLI_LANG", lang)
		rc, b := humanRC(false)
		if rc.emitUnread(nil) != 0 || b.String() != want {
			t.Errorf("%s empty: %q", lang, b.String())
		}
	}
}

// The unread counts are what can be listed (stored or fetched from LINE's
// server), not what is on disk; with no read position the messages shown are
// a fallback that may already be read, and that stays visible.
func TestHumanUnreadCoverage(t *testing.T) {
	chats := []line.UnreadChat{
		{ChatID: "c1", Name: "Server", Type: "open", UnreadCount: 5, AvailableCount: 5, Boundary: "read_marker", FullySynced: true,
			Messages: []line.Message{{Type: "text", Sender: "A", SenderID: "u1", Content: text("hi"), SentAt: "2026-11-05T10:00:00+08:00"}}},
		{ChatID: "c2", Name: "Fallback", Type: "group", UnreadCount: 3, MissingCount: 3, Boundary: "none",
			Messages: []line.Message{{Type: "text", Sender: "B", SenderID: "u2", Content: text("old?"), SentAt: "2026-11-05T09:00:00+08:00"},
				{Type: "text", Sender: "B", SenderID: "u2", Content: text("new"), SentAt: "2026-11-05T09:01:00+08:00"}}},
		{ChatID: "c3", Name: "Gone", Type: "group", UnreadCount: 4, MissingCount: 4, Boundary: "not_stored"},
	}
	for lang, c := range map[string]struct{ wants, bans []string }{
		"en": {
			wants: []string{"5 unread, 5 can be listed, 1 shown", "3 unread, 2 shown",
				"no read position", "may include messages already read", "which of them are unread is not known",
				"4 unread, 0 can be listed, 0 shown", "4 unread cannot be listed", "first unread message is not available"},
			bans: []string{"stored on this PC", "not on this PC", "3 unread cannot be listed", "0 can be listed, 2 shown"},
		},
		"zh-TW": {
			wants: []string{"未讀 5 則，可列出 5 則，這次列出 1 則", "未讀 3 則，這次列出 2 則", "可能已經讀過", "有 4 則未讀無法列出", "找不到第一則未讀訊息"},
			bans:  []string{"本機可讀", "不在這台電腦上", "有 3 則未讀無法列出"},
		},
	} {
		t.Setenv("LINECLI_LANG", lang)
		rc, b := humanRC(false)
		rc.emitUnread(chats)
		out := b.String()
		for _, w := range c.wants {
			if !strings.Contains(out, w) {
				t.Errorf("%s: lacks %q:\n%s", lang, w, out)
			}
		}
		for _, w := range c.bans {
			if strings.Contains(out, w) {
				t.Errorf("%s: has %q:\n%s", lang, w, out)
			}
		}
	}
}

func hit(chatID, chat, sender, senderID, at string) line.SearchHit {
	return line.SearchHit{ChatID: chatID, ChatName: chat, Message: line.Message{Type: "text", Sender: sender, SenderID: senderID, Content: text("x"), SentAt: at}}
}

// Results from chats that share a name stay apart, in their order, with
// labels that tell them apart even when their ids end alike.
func TestHumanSearchChatIdentity(t *testing.T) {
	t.Setenv("LINECLI_LANG", "en")
	const (
		famA   = "c0000000000000000000000000000aaaa1234"
		famB   = "c0000000000000000000000000000bbbb1234"
		anon   = "c00000000000000000000000000000000beef"
		amy1   = "u000000000000000000000000000000x9999"
		amy2   = "u000000000000000000000000000000y9999"
		nobody = "u0000000000000000000000000000000cafe"
	)
	day := "2026-11-05T10:00:00+08:00"
	hits := []line.SearchHit{
		hit(famA, "Family", "Amy", amy1, day), hit(famB, "Family", "Amy", amy2, day),
		hit(famA, "Family", "", nobody, day), hit(anon, "", "Amy", amy1, day),
	}
	rc, b := humanRC(false)
	rc.emitSearch(slices.Clone(hits))
	out := b.String()
	var heads []string
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(ln, "2026-11-05 (UTC") {
			heads = append(heads, ln)
		}
	}
	if len(heads) != 4 || heads[0] == heads[1] || heads[0] != heads[2] || !strings.HasPrefix(heads[0], "Family (…a1234)") || !strings.HasPrefix(heads[1], "Family (…b1234)") {
		t.Errorf("chat headers %q:\n%s", heads, out)
	}
	for _, w := range []string{"Amy (…x9999)", "Amy (…y9999)", "…cafe", "…beef"} {
		if !strings.Contains(out, w) {
			t.Errorf("lacks %q:\n%s", w, out)
		}
	}
	for _, id := range []string{famA, famB, anon, amy1, amy2, nobody} {
		if strings.Contains(out, id) {
			t.Errorf("full id %s without --ids:\n%s", id, out)
		}
	}
	// --ids gives each chat's full id to copy, escaped like any other text.
	hits = append(hits, hit("c\x1b[2Jevil", "Evil", "Eve", "u\x1b]0;x\x07", day))
	rc, b = humanRC(true)
	rc.emitSearch(hits)
	out = b.String()
	for _, w := range []string{"chat_id " + famA, "chat_id " + famB, "chat_id " + anon, `chat_id c\x1b[2Jevil`, `sender_id u\x1b]0;x\x07`} {
		if !strings.Contains(out, w) {
			t.Errorf("--ids lacks %q:\n%s", w, out)
		}
	}
	if strings.ContainsAny(out, "\x1b\x07") {
		t.Errorf("--ids printed control characters: %q", out)
	}
}

// An unresolved display name can contain the raw id on input.
func TestHumanReaderFallbackNames(t *testing.T) {
	t.Setenv("LINECLI_LANG", "en")
	// The reader uses the full id as the display name when a lookup fails.
	hits := []line.SearchHit{
		hit(fmtGroup, fmtGroup, fmtHoA, fmtHoA, "2026-11-05T10:00:00+08:00"),
		hit(fmtGroup, fmtGroup, fmtMe, fmtMe, "2026-11-05T10:01:00+08:00"),
	}
	hits[1].FromMe = true
	rc, out := humanRC(false)
	rc.emitSearch(hits)
	for _, id := range []string{fmtGroup, fmtHoA, fmtMe} {
		if strings.Contains(out.String(), id) {
			t.Errorf("unresolved name printed the full id %s", id)
		}
	}
	if !strings.Contains(out.String(), "…000f") || !strings.Contains(out.String(), "…000a") || !strings.Contains(out.String(), "Me") {
		t.Errorf("expected readable peer and self labels: %s", out)
	}
	tail := strings.Repeat("a", 28)
	labels := idLabels([]string{"c1234" + tail, "u1234" + tail}, []string{"Club", "Club"}, "?")
	if labels[0] == labels[1] || len(labels[0]) > 25 || len(labels[1]) > 25 {
		t.Errorf("near-identical ids need short, distinct labels: %q", labels)
	}
}

// Many senders of one name: labels stay unique and short.
func TestIDLabelsManyCollisions(t *testing.T) {
	const n = 5000
	ids, names := make([]string, n), make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("u%031d", i*10000+1234) // all end in 1234
		names[i] = "Amy"
	}
	labels := idLabels(ids, names, "?")
	seen := map[string]bool{}
	for i, s := range labels {
		if seen[s] || strings.Contains(s, ids[i]) {
			t.Fatalf("label %q (id %s) repeats or shows the full id", s, ids[i])
		}
		seen[s] = true
	}
}

// One chat's results start right under the line that names it.
func TestHumanSingleChatTop(t *testing.T) {
	t.Setenv("LINECLI_LANG", "en")
	day := "2026-11-05T10:00:00+08:00"
	rc, b := humanRC(false)
	rc.humanChat = line.ChatSummary{ChatID: "c00000000000000000000000000000001", Type: "group"}
	rc.emitMessages([]line.Message{{Type: "text", Sender: "A", Content: text("x"), SentAt: day}}, false)
	lines := strings.Split(b.String(), "\n")
	if len(lines) < 3 || !strings.HasPrefix(lines[0], "…0001 (group)  1 message") || lines[1] != "2026-11-05 (UTC+08:00)" {
		t.Errorf("read:\n%s", b.String())
	}
	rc, b = humanRC(false)
	rc.emitSearch([]line.SearchHit{hit("c1", "Book club", "A", "", day), hit("c1", "Book club", "B", "", "2026-11-06T10:00:00+08:00")})
	lines = strings.Split(b.String(), "\n")
	if len(lines) < 3 || lines[0] != "2 results in Book club" || lines[1] != "2026-11-05 (UTC+08:00)" || !strings.Contains(b.String(), "\n\n2026-11-06 (UTC+08:00)\n") {
		t.Errorf("search in one chat:\n%s", b.String())
	}
}

// stubKnownAccounts keeps line status off the real accounts.
func stubKnownAccounts(t *testing.T, all []accountRow) {
	t.Helper()
	saved := knownAccounts
	t.Cleanup(func() { knownAccounts = saved })
	knownAccounts = func() []accountRow { return all }
}

func TestHumanStatus(t *testing.T) {
	old := getStatus
	stubKnownAccounts(t, nil)
	t.Cleanup(func() { getStatus = old })
	full := &line.Status{LineRunning: true, DBPath: `C:\fake\edb`, DBModifiedAt: "2026-11-05T09:20:00+08:00", KeyCached: true,
		NewestMessageAt: "2026-11-05T09:19:00+08:00", OldestMessageAt: "2024-01-02T03:04:05+08:00", StaleChats: &line.StaleChats{Count: 3, ChatIDs: []string{"c1"}}}
	unknown := &line.Status{DBPath: `C:\fake\edb`, Note: "LINE is not running; the database only updates while LINE runs and syncs."}
	for _, c := range []struct {
		lang  string
		st    *line.Status
		wants []string
	}{
		{"zh-TW", full, []string{"LINE：執行中", "本機最新訊息：2026-11-05 09:19（UTC+08:00）", "本機最早訊息：2024-01-02 03:04", "可能缺訊息的聊天室：3 個"}},
		{"zh-TW", unknown, []string{"桌面版 LINE：未偵測到執行中的程序", "本機最新訊息：不明", "可能缺訊息的聊天室：不明", "附註：LINE is not running"}},
		{"en", full, []string{"LINE: running", "Newest stored message: 2026-11-05 09:19 (UTC+08:00)", "Chats missing messages: 3 chats"}},
		{"en", &line.Status{StaleChats: &line.StaleChats{}}, []string{"Newest stored message: unknown", "Chats missing messages: none"}},
		{"zh-TW", &line.Status{Source: "native", Me: "u1", Name: "Wells", Login: "qr"}, []string{"帳號：Wells（line-cli 自己的登入，QR）"}},
		{"en", &line.Status{Source: "native", Me: "u1", Name: "Wells", Login: "qr"}, []string{"Account: Wells (line-cli's own sign-in, QR)"}},
		{"zh-TW", &line.Status{Source: "native", Me: "u2", Name: "Fixture", Email: "a@example.com", Login: "password", Ended: true},
			[]string{"帳號：Fixture a@example.com（line-cli 自己的登入，密碼；LINE 已結束這個登入）"}},
		{"en", &line.Status{Source: "native", Me: "u3", Login: "qr", SignedOut: true}, []string{"Account: u3 (line-cli's own sign-in, QR; signed out, its kept history is read)"}},
		{"zh-TW", &line.Status{Source: "pc"}, []string{"帳號：桌面版 LINE 登入的帳號"}},
		{"en", &line.Status{Source: "pc"}, []string{"Account: the one signed in to LINE for PC"}},
	} {
		t.Setenv("LINECLI_LANG", c.lang)
		getStatus = func() (*line.Status, error) { return c.st, nil }
		code, out, _ := runPlain("status", "--human")
		for _, w := range c.wants {
			// The desktop LINE row is shown on Windows only.
			if desktop := strings.HasPrefix(w, "LINE") || strings.HasPrefix(w, "桌面版"); desktop && runtime.GOOS != "windows" {
				if strings.Contains(out, w) {
					t.Errorf("%s: desktop LINE shown off Windows:\n%s", c.lang, out)
				}
				continue
			}
			if code != 0 || !strings.Contains(out, w) {
				t.Errorf("%s: lacks %q:\n%s", c.lang, w, out)
			}
		}
		// The JSON is what it was.
		code, out, _ = runPlain("status")
		var got line.Status
		if code != 0 || json.Unmarshal([]byte(out), &got) != nil || got.DBPath != c.st.DBPath {
			t.Errorf("status JSON: rc=%d %s", code, out)
		}
		if _, j, _ := runPlain("status", "--json"); j != out {
			t.Errorf("status --json differs: %s", j)
		}
	}
}

// The help for people lists the format flags each command takes, in both
// languages, and the machine help lists the same formats and fields.
func TestFormatHelpPerCommand(t *testing.T) {
	doc := helpDoc()
	for _, c := range doc.Commands {
		s, ok := formatSpecs[c.Name]
		if !ok {
			if len(c.Formats) != 0 || len(c.Fields) != 0 {
				t.Errorf("%s: formats %v fields %v without a spec", c.Name, c.Formats, c.Fields)
			}
			continue
		}
		flags := strings.Join(c.Flags, "\n")
		if !strings.Contains(flags, "--json (") || strings.Contains(flags, "--human (") != s.human || strings.Contains(flags, "--fields LIST") != (s.fields != nil) {
			t.Errorf("%s: flags %q", c.Name, c.Flags)
		}
		for _, lang := range []string{"en", "zh-TW"} {
			t.Setenv("LINECLI_LANG", lang)
			_, out, _ := runPlain(c.Name, "-h")
			if strings.Contains(out, "--human") != s.human || strings.Contains(out, "--fields LIST") != (s.fields != nil) || !strings.Contains(out, "--json") {
				t.Errorf("%s -h (%s): format flags wrong:\n%s", c.Name, lang, out)
			}
		}
	}
	for _, name := range []string{"read", "search", "chats", "contacts", "members"} {
		var got cmdDoc
		_, out, _ := runPlain("help", name, "--json")
		if json.Unmarshal([]byte(out), &got) != nil || len(got.Fields) == 0 || got.Fields[0] == "" {
			t.Errorf("help %s --json: fields %v", name, got.Fields)
		}
	}
}

// A sticker shows as one sticker label, followed by the words of a message
// sticker.
func TestHumanSticker(t *testing.T) {
	for _, c := range []struct {
		content string
		l       lang
		want    string
	}{
		{"[貼圖]", langZhTW, "［貼圖］"},
		{"[貼圖]", langEN, "[sticker]"},
		{"see you", langZhTW, "［貼圖］see you"},
		{"see you", langEN, "[sticker] see you"},
	} {
		if got := humanText(line.Message{Type: "sticker", Content: text(c.content)}, c.l); got != c.want {
			t.Errorf("%q: got %q, want %q", c.content, got, c.want)
		}
	}
}
