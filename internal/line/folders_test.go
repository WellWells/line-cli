package line

import (
	"reflect"
	"strings"
	"testing"
)

func TestChatsFolder(t *testing.T) {
	r := newTestReader(t, nil)
	folder := func(v map[string]any) string { return mustJSON(t, v) }
	set := func(value string) {
		t.Helper()
		if err := r.db.conn.Exec("CREATE TABLE IF NOT EXISTS _setting (_key TEXT, _value TEXT, PRIMARY KEY (_key)); DELETE FROM _setting"); err != nil {
			t.Fatal(err)
		}
		if _, err := r.count("INSERT INTO _setting VALUES ('#chat.folder', ?) RETURNING 1", value); err != nil {
			t.Fatal(err)
		}
	}
	list := func(name string) ([]ChatSummary, error) { return r.ListChats(ChatsOptions{Folder: name}) }

	if got, err := list(""); err != nil || len(got) != 2 {
		t.Fatalf("no settings table: %v, %v", got, err)
	}
	if _, err := list("Work"); err == nil || !strings.Contains(err.Error(), "there are none") {
		t.Errorf("a folder where there are none: %v", err)
	}

	set(mustJSON(t, map[string]any{"value": mustJSON(t, map[string]any{
		"00":       folder(map[string]any{"id": 0, "name": "All", "chatIdArr": []string{}}),
		"01":       folder(map[string]any{"id": 102, "name": "Work", "chatIdArr": []string{chatY, "c_gone"}}),
		"02":       folder(map[string]any{"id": 103, "name": "Empty", "chatIdArr": []string{}}),
		"03":       "not json",
		"revision": 3,
	})}))
	got, err := list("")
	if err != nil {
		t.Fatal(err)
	}
	in := map[string]string{}
	for _, c := range got {
		in[c.ChatID] = c.Folder
	}
	if !reflect.DeepEqual(in, map[string]string{chatX: "", chatY: "Work"}) {
		t.Errorf("folders shown: %v", in)
	}
	if got, err = list("work"); err != nil || len(got) != 1 || got[0].ChatID != chatY {
		t.Errorf("--folder work: %v, %v", got, err)
	}
	if got, err = list("Empty"); err != nil || len(got) != 0 {
		t.Errorf("--folder Empty: %v, %v", got, err)
	}
	_, err = list("Wrok")
	if le, ok := AsError(err); !ok || le.Code != ErrInvalidArgument || !strings.Contains(le.Message, `"Work", "Empty"`) {
		t.Errorf("--folder Wrok: %v", err)
	}

	set(`{"value":"broken"}`)
	if got, err = list(""); err != nil || len(got) != 2 {
		t.Errorf("a setting that does not read: %v, %v", got, err)
	}
}
