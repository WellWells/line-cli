package line

import (
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/ncruces/go-sqlite3"
)

type Announcement struct {
	ID          string `json:"id,omitempty"`
	Text        string `json:"text,omitempty"`
	MessageID   string `json:"message_id,omitempty"`
	URL         string `json:"url,omitempty"`
	CreatedBy   string `json:"created_by,omitempty"`
	CreatedByID string `json:"created_by_id,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	created     int64
}

type AnnouncementPlan struct {
	Action   string `json:"action"`
	To       string `json:"to"`
	ToName   string `json:"to_name"`
	ChatType string `json:"chat_type"`
	Announcement
	DryRun   bool `json:"dry_run"`
	Sent     bool `json:"sent"`
	Verified bool `json:"verified"`
}

func (a *Announcement) link(raw string) {
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() {
		return
	}
	if u.Scheme == "line" && u.Host == "nv" && u.Path == "/chatMsg" {
		a.MessageID = u.Query().Get("messageId")
	} else {
		a.URL = raw
	}
}

func (r *Reader) Announcements(chat string) ([]Announcement, error) {
	c, err := r.ResolveChatInfo(chat, false)
	if err != nil {
		if r.db.IsNative() {
			return nil, err
		}
		if n, e := r.count("SELECT count(*) FROM sqlite_schema WHERE name='_chat'"); e != nil || n != 0 {
			return nil, err
		}
		// An open chat can still have announcements without the chat index.
		if !isOpenChatID(chat) {
			return nil, nil
		}
		c.ChatID = chat
	}
	if c.Type == "thread" {
		return nil, &Error{Code: ErrInvalidArgument, Message: "give the parent open chat for announcements"}
	}
	var rows []Announcement
	if r.db.IsNative() {
		rows, err = r.onlineAnnouncements(c.ChatID)
	} else {
		rows, err = r.storedAnnouncements(c.ChatID)
	}
	if err != nil {
		return nil, err
	}
	if err = r.buildContacts(); err != nil {
		return nil, err
	}
	for i := range rows {
		a := &rows[i]
		a.CreatedBy = r.senderName(a.CreatedByID)
		a.CreatedAt = tsToIso(a.created)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].created != rows[j].created {
			return rows[i].created > rows[j].created
		}
		x, _ := strconv.ParseInt(rows[i].ID, 10, 64)
		y, _ := strconv.ParseInt(rows[j].ID, 10, 64)
		return x > y
	})
	return rows, nil
}

func (r *Reader) storedAnnouncements(chat string) ([]Announcement, error) {
	sql := "SELECT _announcement FROM _chat WHERE _id=?"
	open := isOpenChatID(chat)
	if open {
		sql = "SELECT _announcement FROM _squareChat WHERE _squareChatMid=?"
	}
	var raw string
	err := r.scanOpt(sql, func(st *sqlite3.Stmt) { raw = st.ColumnText(0) }, chat)
	if err != nil || raw == "" {
		return nil, err
	}
	// Keep 64-bit ids exact even when LINE stores them as JSON numbers.
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var items []any
	if dec.Decode(&items) != nil {
		return nil, nil
	}
	var out []Announcement
	for _, v := range items {
		row, ok := v.(map[string]any)
		if !ok {
			continue
		}
		c, _ := row["contents"].(map[string]any)
		a := Announcement{ID: announcementNumber(row["announcementSeq"])}
		at := row["createdTime"]
		if open {
			c, _ = c["textMessageAnnouncementContents"].(map[string]any)
			a.MessageID = metaString(c, "messageId")
			a.CreatedByID = metaString(row, "creator")
			at = row["createdAt"]
		} else {
			a.CreatedByID = metaString(row, "creatorMid")
			a.link(metaString(c, "link"))
		}
		a.Text = metaString(c, "text")
		a.created, _ = strconv.ParseInt(announcementNumber(at), 10, 64)
		out = append(out, a)
	}
	return out, nil
}

func announcementNumber(v any) string {
	s, _ := v.(string)
	if n, ok := v.(json.Number); ok {
		s = n.String()
	}
	if _, err := strconv.ParseUint(s, 10, 63); err != nil {
		return ""
	}
	return s
}
