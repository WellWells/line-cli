package line

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/ncruces/go-sqlite3"
)

// chatFolder is a folder (聊天室分類) you made in LINE for PC.
type chatFolder struct {
	ID    int
	Name  string
	Chats []string `json:"chatIdArr"`
}

// firstOwnFolder is the id of the first folder you make; LINE gives its own
// tabs (all, friends, groups, ...) smaller ones and no chats.
const firstOwnFolder = 100

// folders reads your folders from LINE for PC's settings, in LINE's order. The
// setting holds JSON in a JSON string, and each folder as another; one that
// does not read as expected is left out. A native login has none: LINE keeps
// folders on each computer.
func (r *Reader) folders() ([]chatFolder, error) {
	var setting struct{ Value string }
	if err := r.scanOpt("SELECT _value FROM _setting WHERE _key='#chat.folder'", func(st *sqlite3.Stmt) {
		_ = json.Unmarshal([]byte(st.ColumnText(0)), &setting)
	}); err != nil {
		return nil, err
	}
	var slots map[string]any
	_ = json.Unmarshal([]byte(setting.Value), &slots)
	var out []chatFolder
	for _, k := range sortedKeys(slots) {
		s, _ := slots[k].(string)
		var f chatFolder
		if json.Unmarshal([]byte(s), &f) == nil && f.ID >= firstOwnFolder && f.Name != "" {
			out = append(out, f)
		}
	}
	return out, nil
}

// pickFolder finds the folder called name: exactly, else ignoring case.
func pickFolder(folders []chatFolder, name string) (chatFolder, error) {
	for _, match := range []func(chatFolder) bool{
		func(f chatFolder) bool { return f.Name == name },
		func(f chatFolder) bool { return strings.EqualFold(f.Name, name) },
	} {
		if i := slices.IndexFunc(folders, match); i >= 0 {
			return folders[i], nil
		}
	}
	names := make([]string, len(folders))
	for i, f := range folders {
		names[i] = strconv.Quote(f.Name)
	}
	msg := "no chat folder is named " + strconv.Quote(name)
	if len(names) == 0 {
		return chatFolder{}, &Error{Code: ErrInvalidArgument, Message: msg + ": there are none here (folders are read from LINE for PC, which keeps them on this computer)"}
	}
	return chatFolder{}, &Error{Code: ErrInvalidArgument, Message: msg + " (folders: " + strings.Join(names, ", ") + ")"}
}
