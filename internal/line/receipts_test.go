package line

import (
	"strings"
	"testing"
)

const chatU = midA // the one-to-one chat with Alice

// receiptReader is a reader whose account (midB) sent messages 100 to 400 in
// chat, whose member events are history.
func receiptReader(t *testing.T, chat, history string) map[string]Message {
	t.Helper()
	r := newTestReader(t, []testRow{
		{id: "100", chat: chat, at: 1700000100000, text: "a"},
		{id: "200", chat: chat, at: 1700000200000, text: "b"},
		{id: "300", chat: chat, at: 1700000300000, text: "c"},
		{id: "400", chat: chat, at: 1700000400000, typ: 3, attr: 1},
		{id: "500", chat: chat, at: 1700000500000, text: "theirs"},
	})
	for _, sql := range []string{
		"UPDATE _message SET _from='" + midB + "' WHERE _id<>'500'",
		"INSERT OR IGNORE INTO _chat (_id, _midType) VALUES ('" + chat + "', 0)",
		"UPDATE _chat SET _memberHistory='" + strings.ReplaceAll(history, "\n", "") + "' WHERE _id='" + chat + "'",
	} {
		if err := r.db.conn.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	msgs, err := r.ReadHistory(ReadOptions{ChatArg: chat})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]Message{}
	for _, m := range msgs {
		out[m.ID] = m
	}
	return out
}

func readCounts(msgs map[string]Message) [5]int {
	return [5]int{msgs["100"].ReadCount, msgs["200"].ReadCount, msgs["300"].ReadCount, msgs["400"].ReadCount, msgs["500"].ReadCount}
}

func TestReceiptsOneToOne(t *testing.T) {
	msgs := receiptReader(t, chatU, `{"`+midA+`":[{"type":60,"createdTime":0,"param2":"`+midA+`","param3":"0"},
		{"type":55,"createdTime":1700000250000,"param2":"`+midA+`","param3":"200"}],
		"`+midB+`":[{"type":55,"createdTime":1700000500000,"param3":"500"}]}`)
	if got := readCounts(msgs); got != [5]int{1, 1, 0, 0, 0} {
		t.Errorf("read counts %v", got)
	}
	// LINE keeps the time of the newest message read alone.
	if msgs["100"].ReadAt != "" || msgs["200"].ReadAt != tsToIso(1700000250000) {
		t.Errorf("read at %q, %q", msgs["100"].ReadAt, msgs["200"].ReadAt)
	}
}

func TestReceiptsInAGroup(t *testing.T) {
	const left, late, timed = "u00000000000000000000000000000004", "u00000000000000000000000000000005", "u00000000000000000000000000000006"
	msgs := receiptReader(t, chatX, `{
		"`+midA+`":[{"type":"55","createdTime":"1700000350000","param3":"300"}],
		"`+left+`":[{"type":55,"createdTime":1700000150000,"param3":"100"},{"type":61,"createdTime":1700000220000,"param3":"200"},{"type":55,"createdTime":1700000350000,"param3":"300"}],
		"`+late+`":[{"type":60,"createdTime":1700000250000,"param3":"250"},{"type":55,"createdTime":1700000350000,"param3":"300"}],
		"`+timed+`":[{"type":60,"createdTime":1700000150000,"param3":"0"},{"type":55,"createdTime":1700000350000,"param3":"250"}],
		"x":"odd"}`)
	if got := readCounts(msgs); got != [5]int{2, 3, 3, 0, 0} {
		t.Errorf("read counts %v", got)
	}
	if msgs["300"].ReadAt != "" {
		t.Errorf("a group says only how many read: %q", msgs["300"].ReadAt)
	}
}

func TestReceiptsUnknown(t *testing.T) {
	for _, history := range []string{"", "{}", "broken"} {
		if got := readCounts(receiptReader(t, chatU, history)); got != [5]int{} {
			t.Errorf("%q: read counts %v", history, got)
		}
	}
}
