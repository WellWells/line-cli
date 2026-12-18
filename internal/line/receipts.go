package line

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/ncruces/go-sqlite3"
)

// Who read my messages. LINE keeps, in _chat._memberHistory, the events of
// each other member of a chat that tell: where their reading starts (they
// joined, or the history does), the newest message they read, replaced as they
// read on, and when they left.
const (
	opNotifiedRead  = 55
	opNotifiedJoin  = 60
	opNotifiedLeave = 61
)

// memberEvent is one event, with the fields LINE's operations have. Message is
// where reading starts, the message read, or the last one before they left.
type memberEvent struct {
	Type    looseInt `json:"type"`
	At      looseInt `json:"createdTime"`
	Chat    string   `json:"param1,omitempty"`
	Member  string   `json:"param2"`
	Message looseInt `json:"param3"`
}

// looseInt reads a JSON number or numeric string; anything else is 0.
type looseInt int64

func (n *looseInt) UnmarshalJSON(b []byte) error {
	v, _ := strconv.ParseInt(strings.Trim(string(b), `"`), 10, 64)
	*n = looseInt(v)
	return nil
}

func parseMemberHistory(s string) map[string][]memberEvent {
	h := map[string][]memberEvent{}
	_ = json.Unmarshal([]byte(s), &h)
	return h
}

// readMessage reports whether a member with these events read message id, sent
// at ms, and when, if it is the newest one they read (LINE keeps no other time).
func readMessage(events []memberEvent, id, ms int64) (read bool, at int64) {
	var from memberEvent
	for _, e := range events {
		if e.Type != opNotifiedRead {
			from = e
			continue
		}
		if id < int64(from.Message) || from.Message == 0 && ms < unixMs(int64(from.At)) || id > int64(e.Message) {
			continue
		}
		if id == int64(e.Message) {
			at = int64(e.At)
		}
		return true, at
	}
	return false, 0
}

// markReceipts adds how many people read one of my messages: in a one-to-one
// chat with the time when LINE has it, in a group the count alone, as LINE
// shows it. Nothing is known to have read a message without them: LINE for PC
// keeps only the receipts it received.
func (r *Reader) markReceipts(m *Message, chat string) {
	if !m.FromMe || m.Type == "unsent" || m.Type == "event" || chat == "" || !strings.Contains("ucr", chat[:1]) {
		return
	}
	history, ok := r.history[chat]
	if !ok {
		_ = r.scanOpt("SELECT _memberHistory FROM _chat WHERE _id=?", func(st *sqlite3.Stmt) { history = parseMemberHistory(st.ColumnText(0)) }, chat)
		if r.history == nil {
			r.history = map[string]map[string][]memberEvent{}
		}
		r.history[chat] = history
	}
	id, _ := strconv.ParseInt(m.ID, 10, 64)
	for member, events := range history {
		if r.ownMids[member] {
			continue
		}
		if read, at := readMessage(events, id, m.SentMs); read {
			m.ReadCount++
			if chat[0] == 'u' {
				m.ReadAt = tsToIso(at)
			}
		}
	}
}
