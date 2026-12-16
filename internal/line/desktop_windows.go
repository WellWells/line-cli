package line

import (
	"path/filepath"
	"time"
)

// LINE for PC mode: line-cli reads the LINE app's own database with the key it
// finds in LINE's memory (cached after the first scan). It exists on Windows
// only; desktop_unix.go says so elsewhere.

// Open opens LINE's database. Without a usable cached key it gets the key from
// LINE's memory, starting LINE first if it does not run and mayStartLine is set.
func Open(notify func(string), mayStartLine bool) (*DB, error) {
	loc, err := Locate()
	if err != nil {
		return nil, err
	}
	master, err := resolveKey(loc.MainEdb, false, mayStartLine, notify)
	if err != nil {
		return nil, err
	}
	return openWith(loc.MainEdb, master)
}

// OpenCached opens the database with the cached key only: it never scans
// LINE's memory. It returns a nil DB when no cached key decrypts the database.
func OpenCached() (*DB, error) {
	loc, err := Locate()
	if err != nil {
		return nil, err
	}
	m, ok, err := cachedKey(loc.MainEdb)
	if err != nil || !ok {
		return nil, err
	}
	return openWith(loc.MainEdb, m)
}

func cachedKey(mainEdb string) (key, bool, error) {
	page1, _, err := readFirstPage(mainEdb)
	if err != nil {
		return key{}, false, err
	}
	stored, ok := loadStoredKey()
	if !ok {
		return key{}, false, nil
	}
	m, ok := verifyPassphrase(page1, stored)
	return m, ok, nil
}

func scanForKey(page1 []byte) (string, key, error) {
	cands, err := scanKeyCandidates()
	if err != nil {
		return "", key{}, err
	}
	for _, c := range cands {
		if m, ok := verifyPassphrase(page1, []byte(c)); ok {
			return c, m, nil
		}
	}
	return "", key{}, &Error{Code: ErrNoKeyDecrypted, Message: "Found key candidates but none decrypted the database. LINE may have rotated its key or changed its cipher."}
}

func resolveKey(mainEdb string, forceRescan, mayStartLine bool, notify func(string)) (key, error) {
	page1, _, err := readFirstPage(mainEdb)
	if err != nil {
		return key{}, err
	}
	if !forceRescan {
		if stored, ok := loadStoredKey(); ok {
			if m, ok := verifyPassphrase(page1, stored); ok {
				return m, nil
			}
		}
	}
	if notify != nil {
		notify("scanning LINE memory for the database key (first run; this takes a few seconds)…")
	}
	type scanned struct {
		passphrase string
		master     key
	}
	found, err := whenLineReady(func() (scanned, error) {
		p, m, err := scanForKey(page1)
		return scanned{p, m}, err
	}, mayStartLine, notify)
	if err != nil {
		return key{}, err
	}
	_ = saveKey([]byte(found.passphrase))
	return found.master, nil
}

func (scanProvider) Init(notify func(string)) error {
	loc, err := Locate()
	if err != nil {
		return err
	}
	_, err = resolveKey(loc.MainEdb, true, true, notify)
	return err
}

func Forget() error { return forgetKey() }

func (scanProvider) Status() (*Status, error) {
	loc, err := Locate()
	if err != nil {
		return nil, err
	}
	s := statusFiles(loc.MainEdb)
	s.Source = "pc"
	running, perr := LineRunning()
	switch {
	case perr != nil:
		s.Note = "Could not list processes to check for LINE."
	case !running:
		s.Note = "LINE is not running; the database only updates while LINE runs and syncs."
	}
	s.LineRunning = running
	if err := s.fromDB(OpenCached); err != nil {
		return nil, err
	}
	return s, nil
}

// LineRunning reports whether LINE is running: a LINE.exe whose program file
// says it is LINE, so line-cli's own line.exe does not count. It lists
// processes and reads program files' version information, never LINE's memory.
func LineRunning() (bool, error) {
	_, err := findLineProcess()
	if err == nil {
		return true, nil
	}
	if le, ok := AsError(err); ok && le.Code == ErrLineNotRunning {
		return false, nil
	}
	return false, err
}

// StoppedDataAsOf returns the newest database or WAL modification time when
// LINE.exe is not running, since the local data only changes while it runs.
// It returns "" when LINE is running or its state cannot be told.
func StoppedDataAsOf() string {
	if running, err := LineRunning(); err != nil || running {
		return ""
	}
	loc, err := Locate()
	if err != nil {
		return ""
	}
	return orElse(fileTimeISO(statDBFiles(loc.MainEdb).asOf()), "unknown")
}

// pcDataWrittenAt is when LINE for PC last wrote its database, the zero time
// when there is none.
func pcDataWrittenAt() time.Time {
	loc, err := Locate()
	if err != nil {
		return time.Time{}
	}
	return statDBFiles(loc.MainEdb).asOf()
}

// pcDataName names LINE for PC's database, "" when there is none.
func pcDataName() string {
	loc, err := Locate()
	if err != nil {
		return ""
	}
	return filepath.Base(loc.MainEdb)
}

// UsePC checks that LINE for PC's data can be read on this computer: its
// database opens with its key (cached, or read from LINE, which is started
// if it does not run).
func UsePC(notify func(string)) error {
	db, err := Open(notify, true)
	if err != nil {
		return err
	}
	return db.Close()
}

// hasPCData reports whether LINE for PC's data is on this computer.
func hasPCData() bool {
	_, err := Locate()
	return err == nil
}
