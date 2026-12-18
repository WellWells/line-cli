package cli

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/WellWells/line-cli/internal/line"
)

// --human: what read, search, unread and status print for a person, in the
// help language (lang.go). Chat names, dates, times, senders and text come
// first; long ids only with --ids. Chat content is untrusted, so line breaks
// are indented under the text column and control characters are shown
// escaped: whatever a message says, the next row still starts its own line.
// The stderr notes stay as they are.

var chatTypeNames = map[string][2]string{
	"personal": {"1:1", "個人"}, "official": {"official account", "官方帳號"}, "group": {"group", "群組"},
	"open": {"open chat", "社群"}, "thread": {"thread", "討論串"}, "self": {"your own chat", "自己"},
	"multi": {"room", "多人聊天室"}, "unknown": {"unknown type", "類型不明"},
}

var msgTypeNames = map[string][2]string{
	"image": {"image", "圖片"}, "video": {"video", "影片"}, "audio": {"voice message", "語音訊息"},
	"sticker": {"sticker", "貼圖"}, "file": {"file", "檔案"}, "contact": {"contact", "聯絡人"},
	"location": {"location", "位置"}, "post": {"post", "貼文"}, "template": {"card", "卡片"},
	"flex": {"card", "卡片"}, "event": {"event", "系統訊息"},
}

func chatTypeName(t string, l lang) string {
	if n, ok := chatTypeNames[t]; ok {
		return l.pick(n)
	}
	return t
}

// splitTime splits a sent_at into date, clock and UTC offset as sent_at gives
// them; all "" when it is missing or not a time.
func splitTime(s string) (date, clock, zone string) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return "", "", ""
	}
	return t.Format("2006-01-02"), t.Format("15:04"), "UTC" + t.Format("-07:00")
}

// humanStamp shows a timestamp to the minute with its offset, or unknown.
func humanStamp(s string, l lang) string {
	date, clock, zone := splitTime(s)
	if date == "" {
		return l.pick([2]string{"unknown", "不明"})
	}
	return date + " " + clock + l.pick([2]string{" (" + zone + ")", "（" + zone + "）"})
}

func isBidiControl(r rune) bool {
	return r == 0x061c || r == 0x200e || r == 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
}

// displayLines splits text into the lines a terminal should show: CRLF, CR,
// LF, NEL and the Unicode line and paragraph separators end a line, a tab
// becomes four spaces, and other control characters, including the bidi
// controls that reorder what a terminal shows, are written as \xNN or \uNNNN.
func displayLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var lines []string
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n' || r == '\r' || r == 0x85 || r == 0x2028 || r == 0x2029:
			lines = append(lines, b.String())
			b.Reset()
		case r == '\t':
			b.WriteString("    ")
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r >= 0x80 && r < 0xa0 || isBidiControl(r):
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	return append(lines, b.String())
}

// oneLine shows a name on one line: line breaks become \n.
func oneLine(s string) string { return strings.Join(displayLines(s), `\n`) }

var unknownName = [2]string{"(unknown)", "（不明）"}

// idLabels names things that have an id and a name (chats, senders) for
// people: the name on one line and, where several ids show the same name or
// the name is empty, the end of the id, as long as it takes to tell those ids
// apart (at least 4 characters). Full ids stay out; --ids prints them on
// their own. With neither a name nor an id, the label is empty.
//
// The work is a map pass plus one sort per shared name, so a name thousands
// of senders share costs n log n comparisons, not a scan of every pair.
func idLabels(ids, names []string, empty string) []string {
	shown := make([]string, len(names))
	byName := map[string][]string{} // shown name -> its distinct ids
	seen := map[[2]string]bool{}
	for i := range names {
		if names[i] != ids[i] {
			shown[i] = oneLine(names[i])
		}
		if k := [2]string{shown[i], ids[i]}; ids[i] != "" && !seen[k] {
			seen[k] = true
			byName[shown[i]] = append(byName[shown[i]], ids[i])
		}
	}
	tags := map[string]map[string]string{} // shared name -> id -> short label
	for name, g := range byName {
		if len(g) > 1 || name == "" {
			tags[name] = identityTags(g)
		}
	}
	out := make([]string, len(names))
	for i, name := range shown {
		tag := tags[name][ids[i]]
		switch {
		case tag == "":
			out[i] = orDefault(name, empty)
		case name == "":
			out[i] = tag
		default:
			out[i] = name + " (" + tag + ")"
		}
	}
	return out
}

// identityTags chooses the shortest distinct suffix between four and eight
// bytes. Long shared suffixes get a stable number within this result.
func identityTags(ids []string) map[string]string {
	tags := make(map[string]string, len(ids))
	for width := 4; width <= 8; width++ {
		seen := make(map[string]bool, len(ids))
		for _, id := range ids {
			tag := idTail(id, width)
			if seen[tag] {
				break
			}
			seen[tag] = true
			tags[id] = tag
		}
		if len(seen) == len(ids) {
			return tags
		}
	}
	slices.Sort(ids)
	for i, id := range ids {
		tags[id] = idTail(id, 4) + " #" + strconv.Itoa(i+1)
	}
	return tags
}

// idTail is the last k bytes of id, from the start of a character, after "…"
// when that is not all of it, shown escaped.
func idTail(id string, k int) string {
	if k >= len(id) {
		return oneLine(id)
	}
	start := len(id) - k
	for start > 0 && !utf8.RuneStart(id[start]) {
		start--
	}
	return "…" + oneLine(id[start:])
}

// senderLabels names each message's sender for people: yours as "Me (name)",
// the others by idLabels.
func senderLabels(ms []line.Message, l lang) []string {
	var idx []int
	var ids, names []string
	for i, m := range ms {
		if !m.FromMe {
			idx = append(idx, i)
			ids, names = append(ids, m.SenderID), append(names, m.Sender)
		}
	}
	out := make([]string, len(ms))
	for j, s := range idLabels(ids, names, l.pick(unknownName)) {
		out[idx[j]] = s
	}
	for i, m := range ms {
		switch name := oneLine(m.Sender); {
		case !m.FromMe:
		case name == "" || m.Sender == m.SenderID:
			out[i] = l.pick([2]string{"Me", "我"})
		default:
			out[i] = l.pick([2]string{"Me (" + name + ")", "我（" + name + "）"})
		}
	}
	return out
}

// chatRef is what --ids adds after a chat's name: its full id, escaped, to
// copy; "" without --ids or an id.
func (rc *runCtx) chatRef(id string) string {
	if !rc.ids || id == "" {
		return ""
	}
	return "  (chat_id " + oneLine(id) + ")"
}

// humanText is what a message shows: its text, or for other types a short
// summary in brackets, with forwarded, reply, thread and edited marks.
func humanText(m line.Message, l lang) string {
	s := msgText(m)
	switch {
	case m.Undecryptable:
		s = l.pick([2]string{"[could not be decrypted]", "［無法解密］"})
		if n, ok := msgTypeNames[m.Type]; ok {
			s = l.pick([2]string{"[" + n[langEN] + "] " + s, "［" + n[langZhTW] + "］" + s})
		}
	case m.Type == "unsent" || m.Type == "call":
	default:
		if m.Type == "sticker" && s == line.StickerContent {
			s = "" // the label says it
		}
		if n, ok := msgTypeNames[m.Type]; ok {
			s = l.pick([2]string{strings.TrimSpace("[" + n[langEN] + "] " + s), "［" + n[langZhTW] + "］" + s})
		}
	}
	if s == "" {
		s = "[" + m.Type + "]"
	}
	switch {
	case m.ThreadReplies > 0:
		s = l.pick([2]string{"[thread, " + strconv.FormatInt(m.ThreadReplies, 10) + " replies] ", "［討論串，" + strconv.FormatInt(m.ThreadReplies, 10) + " 則回覆］"}) + s
	case m.ThreadID != "":
		s = l.pick([2]string{"[in thread] ", "［討論串回覆］"}) + s
	}
	if m.ReplyTo != "" {
		s = l.pick([2]string{"[reply] ", "［回覆］"}) + s
	}
	if m.Forwarded {
		s = l.pick([2]string{"[forwarded] ", "［轉傳］"}) + s
	}
	if m.Edited {
		s += l.pick([2]string{" (edited)", "（已編輯）"})
	}
	switch n := strconv.Itoa(m.ReadCount); {
	case m.ReadCount > 1:
		s += l.pick([2]string{" (read by " + n + ")", "（" + n + " 人已讀）"})
	case m.ReadCount == 1:
		s += l.pick([2]string{" (read)", "（已讀）"})
	}
	return s
}

// humanRow is a message, its chat's id and the label idLabels gave the chat.
type humanRow struct {
	chatID, chat string
	msg          line.Message
}

// printMessages prints rows in their order, a header line whenever the date
// (or, withChat, the chat id) changes, then one row per message: time, sender
// and text, its further lines indented under the text.
func (rc *runCtx) printMessages(rows []humanRow, withChat bool, indent string) {
	l := userLang()
	ms := make([]line.Message, len(rows))
	for i, r := range rows {
		ms[i] = r.msg
	}
	labels := senderLabels(ms, l)
	width := 0
	for _, s := range labels {
		width = max(width, min(displayWidth(s), 24))
	}
	cont := indent + strings.Repeat(" ", len("15:04")+2+width+2)
	prev := "\x00"
	for i, r := range rows {
		date, clock, zone := splitTime(r.msg.SentAt)
		if key := r.chatID + "\x00" + date + zone; key != prev {
			if i > 0 {
				fmt.Fprintln(rc.out)
			}
			head := dayHeader(l, date, zone)
			if withChat {
				head = r.chat + l.pick([2]string{"  ", "　"}) + head + rc.chatRef(r.chatID)
			}
			fmt.Fprintln(rc.out, indent+head)
			prev = key
		}
		if clock == "" {
			clock = "--:--"
		}
		lines := displayLines(humanText(r.msg, l))
		pad := strings.Repeat(" ", max(0, width-displayWidth(labels[i])))
		fmt.Fprintf(rc.out, "%s%s  %s%s  %s\n", indent, clock, labels[i], pad, lines[0])
		for _, s := range lines[1:] {
			fmt.Fprintln(rc.out, cont+s)
		}
		if rc.ids {
			var refs []string
			if r.msg.ID != "" {
				refs = append(refs, "id "+oneLine(r.msg.ID))
			}
			if r.msg.SenderID != "" {
				refs = append(refs, "sender_id "+oneLine(r.msg.SenderID))
			}
			if len(refs) > 0 {
				fmt.Fprintln(rc.out, cont+"("+strings.Join(refs, ", ")+")")
			}
		}
	}
}

func dayHeader(l lang, date, zone string) string {
	if date == "" {
		return l.pick([2]string{"unknown date", "日期不明"})
	}
	return date + l.pick([2]string{" (" + zone + ")", "（" + zone + "）"})
}

// moreNote is what a person sees when a list stopped at its limit.
func (rc *runCtx) moreNote(l lang) string {
	if !rc.sum.LimitReached {
		return ""
	}
	return l.pick([2]string{" (limit reached, more may exist; the note on stderr says how to get them)", "（已達上限，可能還有更多；取得方式見 stderr 的提示）"})
}

func (rc *runCtx) humanSearch(v []line.SearchHit) int {
	l := userLang()
	rc.sum.Count, rc.sum.counted = len(v), true
	if len(v) == 0 {
		fmt.Fprintln(rc.out, l.pick([2]string{"No matching messages.", "沒有符合的訊息。"}))
		return 0
	}
	ids, names := make([]string, len(v)), make([]string, len(v))
	oneChat := true
	for i, h := range v {
		ids[i], names[i] = h.ChatID, h.ChatName
		oneChat = oneChat && h.ChatID == v[0].ChatID
	}
	labels := idLabels(ids, names, l.pick(unknownName))
	rows := make([]humanRow, len(v))
	for i, h := range v {
		rows[i] = humanRow{h.ChatID, labels[i], h.Message}
	}
	n := strconv.Itoa(len(v))
	if oneChat {
		// One chat: named once at the top, its results right under it by date.
		fmt.Fprintln(rc.out, l.pick([2]string{plural(len(v), "result", "results") + " in " + labels[0], "在 " + labels[0] + " 找到 " + n + " 則"})+
			rc.moreNote(l)+rc.chatRef(v[0].ChatID))
		rc.printMessages(rows, false, "")
		return 0
	}
	fmt.Fprintln(rc.out, l.pick([2]string{plural(len(v), "result", "results"), "找到 " + n + " 則"})+rc.moreNote(l))
	fmt.Fprintln(rc.out)
	rc.printMessages(rows, true, "")
	return 0
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func (rc *runCtx) humanRead(v []line.Message) int {
	l := userLang()
	rc.sum.Count, rc.sum.counted = len(v), true
	c := rc.humanChat
	name := idLabels([]string{c.ChatID}, []string{c.Name}, l.pick(unknownName))[0]
	title := name + l.pick([2]string{" (" + chatTypeName(c.Type, l) + ")", "（" + chatTypeName(c.Type, l) + "）"})
	if len(v) == 0 {
		fmt.Fprintln(rc.out, title+rc.chatRef(c.ChatID))
		fmt.Fprintln(rc.out, l.pick([2]string{"No messages in this range.", "這段期間沒有訊息。"}))
		return 0
	}
	n := strconv.Itoa(len(v))
	fmt.Fprintln(rc.out, title+l.pick([2]string{"  " + plural(len(v), "message", "messages"), "　" + n + " 則"})+rc.moreNote(l)+rc.chatRef(c.ChatID))
	rows := make([]humanRow, len(v))
	for i, m := range v {
		rows[i] = humanRow{c.ChatID, name, m}
	}
	rc.printMessages(rows, false, "")
	return 0
}

func (rc *runCtx) humanUnread(v []line.UnreadChat) int {
	l := userLang()
	rc.sum.Count, rc.sum.counted = len(v), true
	if len(v) == 0 {
		fmt.Fprintln(rc.out, l.pick([2]string{"No unread messages.", "沒有未讀訊息。"}))
		return 0
	}
	n := strconv.Itoa(len(v))
	fmt.Fprintln(rc.out, l.pick([2]string{"Unread messages in " + plural(len(v), "chat", "chats"), n + " 個聊天室有未讀訊息"})+rc.moreNote(l))
	ids, names := make([]string, len(v)), make([]string, len(v))
	for i, u := range v {
		ids[i], names[i] = u.ChatID, u.Name
	}
	labels := idLabels(ids, names, l.pick(unknownName))
	for i, u := range v {
		fmt.Fprintln(rc.out)
		title := labels[i] + l.pick([2]string{" (" + chatTypeName(u.Type, l), "（" + chatTypeName(u.Type, l)})
		if u.Muted {
			title += l.pick([2]string{", muted", "，已關閉通知"})
		}
		if u.Hidden {
			title += l.pick([2]string{", hidden", "，已隱藏"})
		}
		fmt.Fprintln(rc.out, title+l.pick([2]string{")", "）"})+rc.chatRef(u.ChatID))
		fmt.Fprintln(rc.out, "  "+unreadCounts(u, l))
		for _, s := range unreadCaveats(u, l) {
			fmt.Fprintln(rc.out, "  "+s)
		}
		if len(u.Messages) == 0 {
			continue
		}
		rows := make([]humanRow, len(u.Messages))
		for j, m := range u.Messages {
			rows[j] = humanRow{u.ChatID, labels[i], m}
		}
		rc.printMessages(rows, false, "  ")
	}
	return 0
}

// unreadCounts is one chat's unread count, how many of those can be listed
// (stored, or fetched from LINE's server) and how many are shown. Without a
// read position nothing marks which are unread, so there is no listable count.
func unreadCounts(u line.UnreadChat, l lang) string {
	unread, avail, shown := u.UnreadCount, u.AvailableCount, len(u.Messages)
	if u.Boundary == line.BoundaryNone {
		return l.pick([2]string{fmt.Sprintf("%d unread, %d shown", unread, shown), fmt.Sprintf("未讀 %d 則，這次列出 %d 則", unread, shown)})
	}
	return l.pick([2]string{
		fmt.Sprintf("%d unread, %d can be listed, %d shown", unread, avail, shown),
		fmt.Sprintf("未讀 %d 則，可列出 %d 則，這次列出 %d 則", unread, avail, shown)})
}

// unreadCaveats says, for people, what the counts of one chat do not cover.
func unreadCaveats(u line.UnreadChat, l lang) []string {
	var out []string
	if u.MissingCount > 0 && u.Boundary != line.BoundaryNone {
		out = append(out, l.pick([2]string{
			fmt.Sprintf("%d unread cannot be listed", u.MissingCount),
			fmt.Sprintf("有 %d 則未讀無法列出", u.MissingCount)}))
	}
	if u.Stale {
		out = append(out, l.pick([2]string{
			"may be incomplete: LINE has activity up to " + humanStamp(u.LastActivityAt, l) + ", the newest stored message is from " + humanStamp(u.NewestStoredAt, l),
			"可能不完整：LINE 的最後活動是 " + humanStamp(u.LastActivityAt, l) + "，已儲存的最新訊息是 " + humanStamp(u.NewestStoredAt, l)}))
	}
	switch u.Boundary {
	case line.BoundaryNone:
		if len(u.Messages) > 0 {
			out = append(out, l.pick([2]string{
				"LINE has no read position for this chat: the messages shown are the newest ones and may include messages already read; which of them are unread is not known",
				"LINE 沒有這個聊天室的已讀位置：列出的是最新的訊息，可能已經讀過，無法分辨哪些是未讀"}))
		} else {
			out = append(out, l.pick([2]string{
				"LINE has no read position for this chat and no messages could be listed; which are unread is not known",
				"LINE 沒有這個聊天室的已讀位置，也列不出訊息，無法分辨哪些是未讀"}))
		}
	case line.BoundaryNotStored:
		out = append(out, l.pick([2]string{"the first unread message is not available, so none can be listed", "找不到第一則未讀訊息，無法列出"}))
	case line.BoundaryUnreadCount:
		out = append(out, l.pick([2]string{
			fmt.Sprintf("the read position is uncertain: the newest %d are taken as unread", u.UnreadCount),
			fmt.Sprintf("已讀位置不確定：以最新的 %d 則當作未讀", u.UnreadCount)}))
	}
	if !u.FullySynced && len(out) == 0 {
		out = append(out, l.pick([2]string{"not confirmed complete (LINE may not be running)", "尚未確認完整（LINE 可能沒有在執行）"}))
	}
	return out
}

func (rc *runCtx) humanStatus(v statusView) int {
	s := &v.Status
	l := userLang()
	rc.sum.Count, rc.sum.counted = 1, true
	row := func(label [2]string, value string) {
		fmt.Fprintln(rc.out, l.pick(label)+value)
	}
	if account := humanStatusAccount(s, l); account != "" {
		row([2]string{"Account: ", "帳號："}, account)
	}
	// LINE for PC runs only on Windows; elsewhere the row would say nothing.
	if runtime.GOOS == "windows" {
		running := l.pick([2]string{"running process not detected", "未偵測到執行中的程序"})
		if s.LineRunning {
			running = l.pick([2]string{"running", "執行中"})
		}
		row([2]string{"Desktop LINE: ", "桌面版 LINE："}, running)
	}
	unknown := l.pick([2]string{"unknown", "不明"})
	newest, oldest := unknown, unknown
	if s.NewestMessageAt != "" {
		newest = humanStamp(s.NewestMessageAt, l)
	}
	if s.OldestMessageAt != "" {
		oldest = humanStamp(s.OldestMessageAt, l)
	}
	if s.Messages > 0 {
		row([2]string{"Stored messages: ", "本機訊息數："}, groupDigits(s.Messages)+l.pick([2]string{"", " 則"}))
	}
	row([2]string{"Newest stored message: ", "本機最新訊息："}, newest)
	row([2]string{"Oldest stored message: ", "本機最早訊息："}, oldest)
	stale := unknown
	switch {
	case s.StaleChats == nil:
	case s.StaleChats.Count == 0:
		stale = l.pick([2]string{"none", "沒有"})
	default:
		stale = l.pick([2]string{plural(s.StaleChats.Count, "chat", "chats"), strconv.Itoa(s.StaleChats.Count) + " 個"})
	}
	row([2]string{"Chats missing messages: ", "可能缺訊息的聊天室："}, stale)
	if s.DBPath != "" {
		db := oneLine(s.DBPath)
		var about [][2]string
		if s.DBSize > 0 {
			mb := fmt.Sprintf("%.1f MB", float64(s.DBSize)/(1<<20))
			about = append(about, [2]string{mb, mb})
		}
		if s.DBModifiedAt != "" {
			about = append(about, [2]string{"last written " + humanStamp(s.DBModifiedAt, l), "最後寫入 " + humanStamp(s.DBModifiedAt, l)})
		}
		var en, zh []string
		for _, a := range about {
			en, zh = append(en, a[0]), append(zh, a[1])
		}
		if len(about) > 0 {
			db += l.pick([2]string{" (" + strings.Join(en, ", ") + ")", "（" + strings.Join(zh, "，") + "）"})
		}
		row([2]string{"Database: ", "資料庫："}, db)
	}
	if s.Note != "" {
		row([2]string{"Note: ", "附註："}, oneLine(s.Note))
	}
	rc.humanAccounts(v.Accounts, l)
	return 0
}

// groupDigits writes n with thousands separators.
func groupDigits(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// humanStatusAccount names the account status reads and how it signed in.
func humanStatusAccount(s *line.Status, l lang) string {
	switch s.Source {
	case "pc":
		return l.pick([2]string{"the one signed in to LINE for PC", "桌面版 LINE 登入的帳號"})
	case "native":
	default:
		return ""
	}
	who := oneLine(s.Name)
	if who == "" {
		who = s.Me
	}
	if s.Email != "" {
		who += " " + oneLine(s.Email)
	}
	how := l.pick([2]string{"QR", "QR"})
	if s.Login == "password" {
		how = l.pick([2]string{"password", "密碼"})
	}
	state := ""
	switch {
	case s.Ended:
		state = l.pick([2]string{"; LINE ended this sign-in", "；LINE 已結束這個登入"})
	case s.SignedOut:
		state = l.pick([2]string{"; signed out, its kept history is read", "；已登出，讀取保留的紀錄"})
	}
	return who + l.pick([2]string{" (line-cli's own sign-in, " + how + state + ")", "（line-cli 自己的登入，" + how + state + "）"})
}
