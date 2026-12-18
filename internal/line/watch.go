package line

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ncruces/go-sqlite3"
)

const (
	watchBatch = 1000 // rows read in one pass
	// watchLookback is how far before the start a message may be dated and
	// still count: LINE stores some a moment late, but rows much older are
	// history it loaded when a chat was scrolled, or old rows it rewrote.
	watchLookback = 10 * time.Minute
	// watchSealGrace is how long sealed messages wait for LINE to store their text.
	watchSealGrace = 5 * time.Second
	// watchRecheck re-reads the database even if its files look unchanged.
	watchRecheck     = 30 * time.Second
	watchMaxFailures = 30 // passes in a row that may fail while LINE writes
	// watchChangeWindow is how old a message may be for a change to it to be
	// reported (WatchOptions.Changes).
	watchChangeWindow = 24 * time.Hour
)

// WatchOptions says what Watch follows. Emit gets each new message and returns
// false to end the watch; Stop ends it too.
type WatchOptions struct {
	ChatID          string // "" follows every chat
	IncludeOfficial bool
	// Changes also hands over a message of the last day again when it
	// changes (WatchHit.Change).
	Changes  bool
	Interval time.Duration
	Stop     <-chan struct{}
	Emit     func(WatchHit) bool
}

// WatchHit is a new message, or with Change one that changed: unsent, edited,
// reacted (its reactions) or read (more people read it).
type WatchHit struct {
	SearchHit
	Change string `json:"change,omitempty"`
}

// watchState is what a change to a message shows in.
type watchState struct {
	unsent, edited     bool
	content, reactions string
	reads              int
}

func stateOf(m Message) watchState {
	s := watchState{unsent: m.Type == "unsent", edited: m.Edited, reads: m.ReadCount}
	if m.Content != nil {
		s.content = *m.Content
	}
	if m.Reactions != nil {
		// Who reacted and how, not their names: a new nickname is no reaction.
		r := *m.Reactions
		r.By = make([]Reactor, len(m.Reactions.By))
		for i, by := range m.Reactions.By {
			r.By[i] = Reactor{ID: by.ID, Type: by.Type}
		}
		b, _ := json.Marshal(r)
		s.reactions = string(b)
	}
	return s
}

// changesFrom lists how old became s.
func (s watchState) changesFrom(old watchState) []string {
	if s.unsent {
		if old.unsent {
			return nil
		}
		return []string{"unsent"}
	}
	var out []string
	if s.edited && (!old.edited || s.content != old.content) {
		out = append(out, "edited")
	}
	if s.reactions != old.reactions {
		out = append(out, "reacted")
	}
	if s.reads > old.reads {
		out = append(out, "read")
	}
	return out
}

type watcher struct {
	opt    WatchOptions
	cursor int64 // rows up to this rowid are done
	// cursorID is the message at the cursor's row. SQLite gives a removed
	// last row's rowid to the next row, so when that message is gone, rows
	// after the cursor may hide below it.
	cursorID string
	// history names the file read (historyID): another one was put in its
	// place when it changes.
	history string
	sinceMs int64
	// seen holds the messages handed over, and those already there at the
	// start: a message LINE rewrites into a new row is not new.
	seen map[string]bool
	// holdStart is when the pass first stopped at a sealed row; zero when no
	// row waits. Everything behind that row waits with it, so the wait is
	// shared: a run of sealed rows costs one grace, not one each.
	holdStart time.Time
	// states are the messages of the last day as last seen (Changes).
	states map[string]watchState
}

// PrepareWatch records the current end of history. The caller closes the
// initial reader before starting the loop so writers can commit between polls.
func (r *Reader) PrepareWatch(opt WatchOptions) (func() error, error) {
	w, err := r.newWatcher(opt, time.Now())
	if err != nil {
		return nil, err
	}
	reopen, path := r.db.Reopen, r.db.path
	pass := func(now time.Time) (bool, error) {
		db, err := reopen()
		if err != nil {
			return true, err
		}
		defer db.Close()
		return w.poll(NewReader(db), now)
	}
	return func() error {
		return w.loop(pass, func() string { return changeStamp(path) })
	}, nil
}

func (r *Reader) newWatcher(opt WatchOptions, now time.Time) (*watcher, error) {
	cursor, err := r.lastRowID()
	if err != nil {
		return nil, err
	}
	w := &watcher{opt: opt, cursor: cursor, history: r.historyID(), sinceMs: now.Add(-watchLookback).UnixMilli(), seen: map[string]bool{}}
	if w.cursorID, err = r.idAtRow(cursor); err != nil {
		return nil, err
	}
	err = r.scan("SELECT _id FROM _message WHERE _createdTime>=?", func(st *sqlite3.Stmt) { w.seen[st.ColumnText(0)] = true }, w.sinceMs)
	if err == nil && opt.Changes {
		_, err = w.pollChanges(r, now)
	}
	return w, err
}

// watched reports whether the watch follows a chat.
func (w *watcher) watched(info chatInfo) bool {
	return info.typ != "official" || w.opt.IncludeOfficial || w.opt.ChatID != ""
}

// pollChanges hands over the messages of the last day that changed since the
// pass before, and reports whether to go on. A read receipt covers every
// earlier message too, so only the newest one it changed in a chat is given.
func (w *watcher) pollChanges(r *Reader, now time.Time) (bool, error) {
	if err := r.loadNames(); err != nil {
		return true, err
	}
	first := w.states == nil
	sql, args := "SELECT * FROM _message WHERE _createdTime >= ?", []any{now.Add(-watchChangeWindow).UnixMilli()}
	if w.opt.ChatID != "" {
		sql += " AND _chatId = ?"
		args = append(args, w.opt.ChatID)
	}
	st, err := r.query(sql+" ORDER BY _createdTime, rowid", args...)
	if err != nil || st == nil {
		return true, err
	}
	defer st.Close()
	idx := colIndex(st)
	states := map[string]watchState{}
	var hits []WatchHit
	read := map[string]int{} // chat -> its "read" row in hits
	for st.Step() {
		chatID := st.ColumnText(idx["_chatId"])
		info := r.maps.resolveChat(chatID)
		if !w.watched(info) {
			continue
		}
		m := r.readMessageRow(st, idx)
		states[m.ID] = stateOf(m)
		old, known := w.states[m.ID]
		if !known {
			continue
		}
		for _, c := range states[m.ID].changesFrom(old) {
			h := WatchHit{SearchHit{ChatID: chatID, ChatName: info.name, ChatType: info.typ, Message: m}, c}
			if i, again := read[chatID]; c == "read" && again {
				hits[i] = h
				continue
			} else if c == "read" {
				read[chatID] = len(hits)
			}
			hits = append(hits, h)
		}
	}
	if err := stepErr(st); err != nil {
		return true, err
	}
	w.states = states
	if first {
		return true, nil
	}
	for _, h := range hits {
		if !w.opt.Emit(h) {
			return false, nil
		}
	}
	return true, nil
}

// loadNames loads what a message row is shown with.
func (r *Reader) loadNames() error {
	if err := r.buildMaps(); err != nil {
		return err
	}
	if err := r.buildContacts(); err != nil {
		return err
	}
	return r.buildOwnMids()
}

// historyID names the content of line-cli's own history, which can be replaced
// as a whole; "" for LINE for PC's database and a history never replaced.
func (r *Reader) historyID() string {
	st, _, err := r.db.conn.Prepare("SELECT _value FROM _linecliSync WHERE _key='historyId'")
	if err != nil {
		return ""
	}
	defer st.Close()
	if st.Step() {
		return st.ColumnText(0)
	}
	return ""
}

// idAtRow is the id of the message at rowid, or "" when there is none.
func (r *Reader) idAtRow(rowid int64) (string, error) {
	if rowid <= 0 {
		return "", nil
	}
	id := ""
	err := r.scan("SELECT _id FROM _message WHERE rowid=?", func(st *sqlite3.Stmt) { id = st.ColumnText(0) }, rowid)
	return id, err
}

func (r *Reader) lastRowID() (int64, error) {
	st, err := r.query("SELECT COALESCE(MAX(rowid), 0) FROM _message")
	if err != nil || st == nil {
		return 0, err
	}
	defer st.Close()
	var id int64
	if st.Step() {
		id = st.ColumnInt64(0)
	}
	return id, stepErr(st)
}

// changeStamp changes whenever LINE commits: the -shm header holds the WAL's
// change counter and frame count, which readStamp does not cover. Reading it
// costs far less than opening the database.
func changeStamp(mainEdb string) string {
	return fmt.Sprint(readStamp(mainEdb), readHead(mainEdb+"-shm", 48))
}

func (w *watcher) loop(pass func(time.Time) (bool, error), stamp func() string) error {
	last, lastPass := "", time.Time{}
	failures := 0
	for {
		select {
		case <-w.opt.Stop:
			return nil
		case <-time.After(w.opt.Interval):
		}
		now := time.Now()
		cur := stamp()
		if cur == last && now.Sub(lastPass) < watchRecheck && w.holdStart.IsZero() {
			continue
		}
		more, err := pass(now)
		if err != nil {
			if failures++; failures >= watchMaxFailures {
				return err
			}
			continue
		}
		failures, last, lastPass = 0, cur, now
		if !more {
			return nil
		}
	}
}

// poll hands over what is new, then what changed, and reports whether to go on.
func (w *watcher) poll(r *Reader, now time.Time) (bool, error) {
	if w.opt.Changes && r.historyID() != w.history {
		w.states = nil // another history: nothing to compare with
	}
	more, err := w.pollNew(r, now)
	if err != nil || !more || !w.opt.Changes {
		return more, err
	}
	return w.pollChanges(r, now)
}

// pollNew hands over the rows after the cursor and reports whether to go on.
func (w *watcher) pollNew(r *Reader, now time.Time) (bool, error) {
	last, err := r.lastRowID()
	if err != nil {
		return true, err
	}
	at, err := r.idAtRow(w.cursor)
	if err != nil {
		return true, err
	}
	history := r.historyID()
	if last < w.cursor || at != w.cursorID || history != w.history {
		// Rows at the end went away, so new rows may have taken rowids
		// already passed: look again at the whole window. seen keeps out
		// what was handed over.
		w.cursor, w.cursorID, w.history = 0, "", history
	}
	if last <= w.cursor {
		return true, nil
	}
	if err := r.loadNames(); err != nil {
		return true, err
	}
	sql := "SELECT rowid AS _rowid, * FROM _message WHERE rowid > ? AND _createdTime >= ?"
	args := []any{w.cursor, w.sinceMs}
	if w.opt.ChatID != "" {
		sql += " AND _chatId = ?"
		args = append(args, w.opt.ChatID)
	}
	st, err := r.query(sql+" ORDER BY rowid LIMIT "+fmt.Sprint(watchBatch), args...)
	if err != nil || st == nil {
		return true, err
	}
	defer st.Close()
	idx := colIndex(st)
	col := func(name string) int {
		if i, ok := idx[name]; ok {
			return i
		}
		return -1
	}
	rows := 0
	for st.Step() {
		rows++
		rowid, id, chatID := st.ColumnInt64(col("_rowid")), st.ColumnText(col("_id")), st.ColumnText(col("_chatId"))
		created := st.ColumnInt64(col("_createdTime"))
		if w.seen[id] || created < w.sinceMs {
			w.cursor, w.cursorID = rowid, id
			continue
		}
		info := r.maps.resolveChat(chatID)
		if !w.watched(info) {
			w.cursor, w.cursorID = rowid, id
			continue
		}
		m := r.readMessageRow(st, idx)
		if m.Undecryptable {
			if w.holdStart.IsZero() {
				w.holdStart = now
			}
			// A message newer than the wait gets a whole grace of its own.
			if now.Before(laterOf(w.holdStart, time.UnixMilli(created)).Add(watchSealGrace)) {
				return true, stepErr(st) // the next pass starts at this row
			}
		}
		w.cursor, w.cursorID = rowid, id
		w.seen[id] = true
		if !w.opt.Emit(WatchHit{SearchHit: SearchHit{ChatID: chatID, ChatName: info.name, ChatType: info.typ, Message: m}}) {
			return false, nil
		}
	}
	if err := stepErr(st); err != nil {
		return true, err
	}
	w.holdStart = time.Time{}
	if rows < watchBatch && last != w.cursor {
		// Rows of other chats, or older ones, need no second look.
		if w.cursorID, err = r.idAtRow(last); err != nil {
			return true, err
		}
		w.cursor = last
	}
	return true, nil
}

func laterOf(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
