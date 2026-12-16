package line

import (
	"os"
	"strings"
	"time"
)

const maxStaleIDs = 5

type StaleChats struct {
	Count   int      `json:"count"`
	ChatIDs []string `json:"chat_ids"`
}

type Status struct {
	// Source is the account read: native (line-cli's own sign-in) or pc
	// (LINE for PC's data). For a native one: its id, its name once it has
	// synced, its email for a password login, and how it signed in (qr or
	// password); signed_out when it is signed out with its history kept,
	// ended when LINE ended its sign-in.
	Source        string `json:"source"`
	Me            string `json:"me,omitempty"`
	Name          string `json:"name,omitempty"`
	Email         string `json:"email,omitempty"`
	Login         string `json:"login,omitempty"`
	SignedOut     bool   `json:"signed_out,omitempty"`
	Ended         bool   `json:"ended,omitempty"`
	LineRunning   bool   `json:"line_running"`
	DBPath        string `json:"db_path"`
	DBSize        int64  `json:"db_size_bytes"`
	DBModifiedAt  string `json:"db_modified_at,omitempty"`
	WALModifiedAt string `json:"wal_modified_at,omitempty"`
	KeyCached     bool   `json:"key_cached"`
	// Messages counts the messages stored here, events included.
	Messages        int         `json:"messages,omitempty"`
	NewestMessageAt string      `json:"newest_message_at,omitempty"`
	OldestMessageAt string      `json:"oldest_message_at,omitempty"`
	StaleChats      *StaleChats `json:"stale_chats,omitempty"`
	Note            string      `json:"note,omitempty"`
}

// GetStatus reports whether LINE runs and how fresh the local database is.
// It uses the cached key only; it never reads LINE's memory or the network.
func GetStatus() (*Status, error) {
	return SelectProvider().Status()
}

func statusFiles(path string) *Status {
	d := statDBFiles(path)
	return &Status{
		DBPath: path, DBSize: d.size, DBModifiedAt: fileTimeISO(d.modTime), WALModifiedAt: fileTimeISO(d.walMod),
	}
}

// fromDB fills the database fields through open, which yields a nil DB when no
// cached key works. Like withReader it tries once more after a checkpoint or
// a WAL caught mid-write.
func (s *Status) fromDB(open func() (*DB, error)) error {
	for attempt := 0; ; attempt++ {
		db, err := open()
		if err != nil {
			return err
		}
		if db == nil {
			s.Note = strings.TrimSpace(s.Note + " No usable cached key; the next read command scans LINE's memory for it (LINE must be running).")
			return nil
		}
		s.KeyCached = true
		err = NewReader(db).fillStatus(s)
		changed := db.Changed()
		db.Close()
		if le, _ := AsError(err); attempt == 0 && (changed || le != nil && le.Code == ErrDBUnreadable && !le.schema) {
			continue
		}
		if changed && err == nil {
			return ChangedWhileRead()
		}
		return err
	}
}

func (r *Reader) fillStatus(s *Status) error {
	states, err := r.chatStates("")
	if err != nil {
		return err
	}
	opts, err := r.chatOptions()
	if err != nil {
		return err
	}
	var newest, oldest int64
	stale := &StaleChats{ChatIDs: []string{}}
	for _, f := range states {
		newest = max(newest, f.NewestStored)
		if f.OldestStored != 0 && (oldest == 0 || f.OldestStored < oldest) {
			oldest = f.OldestStored
		}
		// Thread chats keep their replies on the server and hidden chats are
		// often cleared, so neither says anything about sync health.
		if !f.Stale() || opts[f.ChatID].hidden || IsThreadChat(f.ChatID) {
			continue
		}
		stale.Count++
		if len(stale.ChatIDs) < maxStaleIDs {
			stale.ChatIDs = append(stale.ChatIDs, f.ChatID)
		}
	}
	s.NewestMessageAt, s.OldestMessageAt, s.StaleChats = tsToIso(newest), tsToIso(oldest), stale
	st, err := r.query("SELECT count(*) FROM _message")
	if err != nil || st == nil {
		return err
	}
	defer st.Close()
	if st.Step() {
		s.Messages = st.ColumnInt(0)
	}
	return stepErr(st)
}

func fileTimeISO(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02T15:04:05-07:00")
}

type dbFiles struct {
	size            int64
	modTime, walMod time.Time
}

func statDBFiles(mainEdb string) dbFiles {
	var d dbFiles
	if fi, err := os.Stat(mainEdb); err == nil {
		d.size, d.modTime = fi.Size(), fi.ModTime()
	}
	if fi, err := os.Stat(mainEdb + "-wal"); err == nil {
		d.walMod = fi.ModTime()
	}
	return d
}

func (d dbFiles) asOf() time.Time {
	if d.walMod.After(d.modTime) {
		return d.walMod
	}
	return d.modTime
}
