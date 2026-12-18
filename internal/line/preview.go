package line

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// PreviewResult describes one media message and whether its bytes were recovered
// from LINE's local cache.
type PreviewResult struct {
	ID       string `json:"id"`
	ChatID   string `json:"chat_id"`
	ChatName string `json:"chat_name"`
	Type     string `json:"type"`
	Sender   string `json:"sender"`
	SenderID string `json:"sender_id,omitempty"`
	SentAt   string `json:"sent_at,omitempty"`
	FromMe   bool   `json:"from_me,omitempty"`
	Status   string `json:"status"` // saved | not_cached | server_only | unsupported | write_failed
	SavedAs  string `json:"saved_as,omitempty"`
	Bytes    int    `json:"bytes,omitempty"`
	Note     string `json:"note,omitempty"`
}

// PreviewOptions controls which messages Preview considers.
type PreviewOptions struct {
	ChatArg string
	SinceTs int64
	UntilTs int64
	Limit   int
	OutDir  string
	Notify  func(string)
}

// previewSource, when set (full edition), fetches a preview LINE for PC has
// not cached from LINE's server; for a native login nothing is cached. It
// returns a getter for (sid, oid, message id) or why there is none.
var previewSource func(p Provider, notify func(string)) (func(sid, oid, messageID string) ([]byte, string), error)

// previewAddress, when set (full edition), fetches the preview an official
// account gave by address (PREVIEW_URL): its images are not sealed and have
// no object on LINE's file server. It returns why it cannot.
var previewAddress func(addr string) ([]byte, string)

// officialAddress is the address key of meta holds when an official account
// sent the message in its own chat, else "": anyone else could name any
// address.
func officialAddress(chatType, chatID, from string, meta map[string]any, key string) string {
	if chatType != "official" || from != chatID {
		return ""
	}
	return metaString(meta, key)
}

// openChatMediaNote explains why preview cannot show open-chat (Square)
// media: its cached thumbnails are encrypted with a client-wide key instead of
// a per-message one. download fetches it from LINE's server, where it is not
// sealed.
const openChatMediaNote = "open-chat media: its cached preview cannot be opened; download fetches the media from LINE's server"

// isOpenChatMessage reports whether _toType marks an open chat (4) or one of its threads (7).
func isOpenChatMessage(toType int64) bool { return toType == 4 || toType == 7 }

// Preview recovers locally-cached media (image and video thumbnails) for a chat,
// decrypts each with its per-message keyMaterial, and writes them to OutDir.
// Like read, it takes the first N from --since when given, otherwise the newest
// N up to --until or now; results are always oldest first.
//
// LINE only caches medium-resolution thumbnails of images and video poster
// frames; full-resolution originals and shared files (type 14) live only on
// LINE's obs servers and are never on disk unless explicitly saved, so they are
// reported with status "server_only" rather than recovered.
func (r *Reader) Preview(opt PreviewOptions) ([]PreviewResult, error) {
	if err := r.buildMaps(); err != nil {
		return nil, err
	}
	if err := r.buildContacts(); err != nil {
		return nil, err
	}
	if err := r.buildOwnMids(); err != nil {
		return nil, err
	}
	chatID, err := r.ResolveChat(opt.ChatArg, false)
	if err != nil {
		return nil, err
	}
	outDir, err := absOutDir(opt.OutDir, DefaultMediaDir())
	if err != nil {
		return nil, err
	}

	where := []string{"_chatId=?", "_contentType IN (1,2,14)", sqlPlainKind}
	params := []any{chatID}
	if opt.SinceTs != 0 {
		where = append(where, "_createdTime>=?")
		params = append(params, opt.SinceTs*1000)
	}
	if opt.UntilTs != 0 {
		where = append(where, "_createdTime<=?")
		params = append(params, untilMs(opt.UntilTs))
	}
	newest := opt.SinceTs == 0
	order := "ASC"
	if newest {
		order = "DESC"
	}
	sql := "SELECT _id,_from,_toType,_contentType,_contentInfo,_createdTime,_contentMetadata FROM _message WHERE " +
		strings.Join(where, " AND ") + " ORDER BY _createdTime " + order + " LIMIT ?"
	st, err := r.query(sql, append(params, saneLimit(opt.Limit, DefaultPreviewLimit))...)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, nil
	}
	defer st.Close()
	info := r.maps.resolveChat(chatID)

	type row struct {
		res   PreviewResult
		ct    int64
		open  bool
		km    string
		thumb string
		sid   string
		oid   string
		addr  string // an official account's address for the preview
	}
	var rows []row
	for st.Step() {
		from := st.ColumnText(1)
		ci := parseMeta(st.ColumnText(4))
		meta := parseMeta(st.ColumnText(6))
		rows = append(rows, row{
			res: PreviewResult{
				ID:       st.ColumnText(0),
				ChatID:   chatID,
				ChatName: info.name,
				Type:     orElse(contentType[st.ColumnInt64(3)], "type"),
				Sender:   r.displaySender(from, st.ColumnText(4), ""),
				SenderID: from,
				SentAt:   tsToIso(st.ColumnInt64(5)),
				FromMe:   from != "" && r.ownMids[from],
			},
			ct:    st.ColumnInt64(3),
			open:  isOpenChatMessage(st.ColumnInt64(2)),
			km:    metaString(ci, "keyMaterial"),
			thumb: metaString(ci, "thumbPath"),
			sid:   metaString(meta, "SID"),
			oid:   metaString(meta, "OID"),
			addr:  officialAddress(info.typ, chatID, from, meta, "PREVIEW_URL"),
		})
	}
	if err := stepErr(st); err != nil {
		return nil, err
	}
	if newest {
		reverse(rows)
	}

	out := make([]PreviewResult, 0, len(rows))
	var dest *os.Root
	defer func() {
		if dest != nil {
			dest.Close()
		}
	}()
	// A native login has no cached thumbnails: fetch them from LINE's server.
	var fetch func(sid, oid, messageID string) ([]byte, string)
	var fetchErr error
	fetched := false
	remote := func() bool {
		if !fetched {
			fetched = true
			if r.db.IsNative() && previewSource != nil {
				fetch, fetchErr = previewSource(r.Provider(), opt.Notify)
			}
		}
		return fetch != nil
	}
	for _, rw := range rows {
		res := rw.res
		online := rw.thumb == "" && rw.km != "" && rw.sid != "" && rw.oid != "" && !rw.open && rw.ct != 14 && remote()
		direct := rw.thumb == "" && rw.km == "" && rw.addr != "" && rw.ct != 14 && previewAddress != nil
		switch {
		case direct:
		case rw.open:
			res.Status = "unsupported"
			res.Note = openChatMediaNote
		case rw.ct == 14:
			res.Status = "server_only"
			res.Note = "file is not cached locally; only on LINE's server"
		case online:
		case fetchErr != nil && rw.thumb == "":
			res.Status = "not_cached"
			res.Note = "could not fetch the preview from LINE: " + fetchErr.Error()
		case rw.thumb == "" || rw.km == "":
			res.Status = "not_cached"
			res.Note = "no cached thumbnail on this PC"
		}
		if res.Status != "" {
			out = append(out, res)
			continue
		}
		var blob []byte
		if direct {
			var herr string
			if blob, herr = previewAddress(rw.addr); herr != "" {
				res.Status = "not_cached"
				res.Note = "could not fetch the preview: " + herr
				out = append(out, res)
				continue
			}
		} else if online {
			var herr string
			if blob, herr = fetch(rw.sid, rw.oid, res.ID); herr != "" {
				res.Status = "not_cached"
				res.Note = "could not fetch the preview from LINE: " + herr
				out = append(out, res)
				continue
			}
		} else if blob, err = r.db.readThumbnail(rw.thumb); err != nil {
			res.Status = "not_cached"
			res.Note = "thumbnail unavailable in the local cache"
			out = append(out, res)
			continue
		}
		plain := blob // an official account's preview is not sealed
		if !direct {
			if plain, err = decryptE2EEFile(rw.km, blob); err != nil {
				res.Status = "not_cached"
				res.Note = "decrypt failed: " + err.Error()
				out = append(out, res)
				continue
			}
		}
		name := previewFileName(res.SentAt, res.ID, plain)
		if !filepath.IsLocal(name) || filepath.Base(name) != name {
			res.Status = "write_failed"
			res.Note = "invalid preview filename"
			out = append(out, res)
			continue
		}
		if dest == nil {
			if err := os.MkdirAll(outDir, 0o700); err != nil {
				return nil, &Error{Code: ErrInvalidArgument, Message: "cannot create output directory: " + err.Error()}
			}
			dest, err = os.OpenRoot(outDir)
			if err != nil {
				return nil, &Error{Code: ErrInvalidArgument, Message: "cannot open output directory: " + err.Error()}
			}
		}
		saved, err := saveInRoot(dest, name, plain)
		if err != nil {
			res.Status = "write_failed"
			res.Note = "write failed: " + err.Error()
			out = append(out, res)
			continue
		}
		res.Status = "saved"
		res.SavedAs = filepath.Join(outDir, saved)
		res.Bytes = len(plain)
		if rw.ct == 2 {
			res.Note = "video poster thumbnail (not the full clip)"
		}
		out = append(out, res)
	}
	return out, nil
}

// saveInRoot writes plain as name in root and returns the name it got. A file
// already there is never written through, since it may be a hard link to a
// file elsewhere: it is reused when it holds these bytes, else left alone
// beside a new "name (2).ext".
func saveInRoot(root *os.Root, name string, plain []byte) (string, error) {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := uint32(1); ; n++ {
		path := name
		if n > 1 {
			path = stem + " (" + itoa(n) + ")" + ext
		}
		f, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			if st, serr := root.Lstat(path); serr == nil && !st.Mode().IsRegular() {
				return "", errors.New(path + " is in the way and is not a file")
			}
			if old, rerr := root.ReadFile(path); rerr == nil && bytes.Equal(old, plain) {
				return path, nil
			}
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(plain)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			root.Remove(path)
			return "", err
		}
		return path, nil
	}
}

func (db *DB) readThumbnail(name string) ([]byte, error) {
	if db.mediaRoot == "" {
		return os.ReadFile(name)
	}
	root, err := os.OpenRoot(db.mediaRoot)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}

// absOutDir returns dir (or fallback when dir is empty) as an absolute path, so
// saved_as is absolute whatever the caller's working directory.
func absOutDir(dir, fallback string) (string, error) {
	if dir == "" {
		dir = fallback
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", &Error{Code: ErrInvalidArgument, Message: "invalid output directory: " + err.Error()}
	}
	return abs, nil
}

// previewFileName builds a stable, sortable file name from the send time and id,
// with an extension sniffed from the decrypted bytes.
func previewFileName(sentAt, id string, b []byte) string {
	ts := sentAt
	if t, err := time.Parse("2006-01-02T15:04:05-07:00", sentAt); err == nil {
		ts = t.Format("20060102-150405")
	}
	return ts + "_" + id + sniffExt(b)
}

func sniffExt(b []byte) string {
	switch {
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return ".jpg"
	case len(b) >= 8 && string(b[:8]) == "\x89PNG\r\n\x1a\n":
		return ".png"
	case len(b) >= 6 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a"):
		return ".gif"
	case len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return ".webp"
	case len(b) >= 12 && string(b[4:8]) == "ftyp" && string(b[8:11]) == "M4A":
		return ".m4a"
	case len(b) >= 12 && string(b[4:8]) == "ftyp" && string(b[8:12]) == "qt  ":
		return ".mov"
	case len(b) >= 12 && string(b[4:8]) == "ftyp" && slices.Contains([]string{"heic", "heix", "heim", "heis", "hevc", "hevx", "mif1", "msf1"}, string(b[8:12])):
		return ".heic"
	case len(b) >= 12 && string(b[4:8]) == "ftyp" && (string(b[8:12]) == "avif" || string(b[8:12]) == "avis"):
		return ".avif"
	case len(b) >= 12 && string(b[4:8]) == "ftyp":
		return ".mp4"
	default:
		return ".bin"
	}
}
