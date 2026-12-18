package line

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// duplicateWindow is how long an identical send to the same chat is refused.
const duplicateWindow = 10 * time.Minute

// resultPending is logged just before the POST; a later line with the same
// client_message_id records the outcome. A PENDING line with no outcome means
// the process stopped while the message may have been on its way.
const resultPending = "PENDING"

// sendLogEntry is one line of send-log.jsonl. It records who and when, and a
// hash of the text; never the text itself.
type sendLogEntry struct {
	Time string `json:"time"`
	// Account is the account that sent; entries from before it was logged
	// have none and count for every account.
	Account string `json:"account,omitempty"`
	To      string `json:"to"`
	// Action is the kind of write: "" for a text message, actionFile for a
	// file, else a reaction, unsend or notes, albums or polls write.
	// MessageID names the message or item it acts on.
	Action          string `json:"action,omitempty"`
	MessageID       string `json:"message_id,omitempty"`
	SHA256          string `json:"sha256"`
	Length          int    `json:"length"`
	Result          string `json:"result"`
	MaybeDelivered  bool   `json:"maybe_delivered,omitempty"`
	ServerMessageID string `json:"server_message_id,omitempty"`
	ClientMessageID string `json:"client_message_id,omitempty"`
}

// mayHaveSent reports whether the logged attempt was, or may have been,
// delivered.
func (e sendLogEntry) mayHaveSent() bool {
	return e.Result == "OK" || e.Result == string(ErrSendUncertain) || e.Result == resultPending || e.MaybeDelivered
}

func (e sendLogEntry) outcome() string {
	switch {
	case e.Result == "OK":
		return "result OK"
	case e.Result == resultPending:
		return "interrupted before LINE answered, so it may have been delivered"
	}
	return "result " + e.Result + ", so it may have been delivered"
}

func duplicateError(dup sendLogEntry) error {
	switch dup.Action {
	case "group_create":
		return duplicateErrorFor(dup, "a group with the same name and members", "line chats")
	case "sticker":
		return duplicateErrorFor(dup, "the same sticker", "line read "+dup.To)
	case "forward":
		return duplicateErrorFor(dup, "the same message", "line read "+dup.To)
	}
	return duplicateErrorFor(dup, "the same text", "line read "+dup.To)
}

// duplicateErrorFor is DUPLICATE_SEND for what was sent (as "the same
// text"); check is the command that shows whether it arrived.
func duplicateErrorFor(dup sendLogEntry, what, check string) error {
	return &Error{Code: ErrDuplicateSend, Message: what + " was already sent, or possibly sent, to " + dup.To + " at " + dup.Time + " (" + dup.outcome() + "); check with '" + check + "' and add --allow-duplicate only if you really mean to send it again"}
}

func sendLogPath() string { return filepath.Join(storeDir(), "send-log.jsonl") }

// lockSendLog takes an exclusive lock on send.lock, waiting up to 10 s. The
// system releases it when the file closes or the process dies, so an
// interrupted send never leaves it stuck.
func lockSendLog() (func(), error) {
	return lockFile(filepath.Join(storeDir(), "send.lock"))
}

// actionFile is the Action of a file message.
const actionFile = "file"

// sendKey says which logged writes count as the same one: the same account,
// chat and kind of write, with the same hash.
type sendKey struct{ account, to, action, sum string }

func (e sendLogEntry) key() sendKey { return sendKey{e.Account, e.To, e.Action, e.SHA256} }

// matches reports whether e is a write of k. An entry from before accounts
// were logged counts for every account, and as a text and a file message
// alike when it has no action.
func (k sendKey) matches(e sendLogEntry) bool {
	if e.To != k.to || e.SHA256 != k.sum {
		return false
	}
	legacy := e.Account == ""
	if !legacy && k.account != "" && e.Account != k.account {
		return false
	}
	return e.Action == k.action || legacy && e.Action == "" && k.action == actionFile
}

func appendSendLog(e sendLogEntry) error {
	if e.Time == "" {
		e.Time = time.Now().Format(time.RFC3339)
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(storeDir(), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(sendLogPath(), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	// A line cut short when a process died has no newline; end it first,
	// or this entry would join it and be lost.
	line := append(b, '\n')
	if st, err := f.Stat(); err == nil && st.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, st.Size()-1); err != nil {
			f.Close()
			return err
		}
		if last[0] != '\n' {
			line = append([]byte{'\n'}, line...)
		}
	}
	if _, err := f.Write(line); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// recentDuplicate returns the newest logged write of k within
// duplicateWindow that was, or may have been, delivered. A line with an
// outcome replaces the PENDING line of the same client_message_id. A log it
// cannot read is an error: a send must not go out unchecked.
func recentDuplicate(k sendKey, now time.Time) (sendLogEntry, bool, error) {
	f, err := os.Open(sendLogPath())
	if errors.Is(err, os.ErrNotExist) {
		return sendLogEntry{}, false, nil
	}
	if err != nil {
		return sendLogEntry{}, false, err
	}
	defer f.Close()
	var entries []sendLogEntry
	byClient := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 4096), 1<<20)
	for sc.Scan() {
		var e sendLogEntry
		// A line cut short when a process died is skipped; appendSendLog
		// keeps it from swallowing the next one.
		if json.Unmarshal(sc.Bytes(), &e) != nil || !k.matches(e) {
			continue
		}
		if i, ok := byClient[e.ClientMessageID]; ok && e.ClientMessageID != "" {
			entries[i] = e
			continue
		}
		byClient[e.ClientMessageID] = len(entries)
		entries = append(entries, e)
	}
	if err := sc.Err(); err != nil {
		return sendLogEntry{}, false, err
	}
	var hit sendLogEntry
	found := false
	for _, e := range entries {
		if !e.mayHaveSent() {
			continue
		}
		t, err := time.Parse(time.RFC3339, e.Time)
		if err != nil || now.Sub(t) > duplicateWindow {
			continue
		}
		hit, found = e, true
	}
	return hit, found, nil
}

// dryRunDuplicate is recentDuplicate for a preview, which only warns: a log
// it cannot read finds nothing.
func dryRunDuplicate(k sendKey) (sendLogEntry, bool) {
	e, ok, err := recentDuplicate(k, time.Now())
	return e, ok && err == nil
}

// claimSend re-checks the duplicate guard and logs e as PENDING under a lock,
// so a concurrent identical send is refused, and so is a later one if this
// process dies before LINE answers. On error nothing has been sent.
func claimSend(e sendLogEntry, allowDuplicate bool) error {
	return claimSendFor(e, allowDuplicate, duplicateError)
}

// claimSendFor is claimSend whose DUPLICATE_SEND error is dupErr's.
func claimSendFor(e sendLogEntry, allowDuplicate bool, dupErr func(sendLogEntry) error) error {
	unlock, err := lockSendLog()
	if err != nil {
		return &Error{Code: ErrSendFailed, Message: "not sent: could not lock the send log: " + err.Error()}
	}
	defer unlock()
	if !allowDuplicate {
		dup, ok, err := recentDuplicate(e.key(), time.Now())
		if err != nil {
			return &Error{Code: ErrSendFailed, Message: "not sent: could not read the send log, which guards against sending twice: " + err.Error()}
		}
		if ok {
			return dupErr(dup)
		}
	}
	e.Result, e.Time = resultPending, ""
	if err := appendSendLog(e); err != nil {
		return &Error{Code: ErrSendFailed, Message: "not sent: could not write the send log: " + err.Error()}
	}
	return nil
}
