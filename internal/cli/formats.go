package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/WellWells/line-cli/internal/line"
)

// formatSpec says which output choices a data command offers beyond its
// default JSON. Parsing (parseArgs) and both helps read it, so what a
// command's help lists is what it accepts.
type formatSpec struct {
	text   bool         // has its own --text output
	human  bool         // --human: a readable view for people
	stream bool         // watch emits one object per event
	fields reflect.Type // row whose top-level JSON fields --fields picks; nil: no --fields
}

var formatSpecs = map[string]formatSpec{
	"status":    {human: true},
	"init":      {},
	"chats":     {text: true, fields: reflect.TypeFor[line.ChatSummary]()},
	"contacts":  {text: true, fields: reflect.TypeFor[line.ContactSummary]()},
	"members":   {text: true, fields: reflect.TypeFor[line.Member]()},
	"read":      {text: true, human: true, fields: reflect.TypeFor[line.Message]()},
	"search":    {text: true, human: true, fields: reflect.TypeFor[line.SearchHit]()},
	"find-file": {text: true},
	"stats":     {text: true},
	"preview":   {text: true},
	"download":  {text: true},
	"unread":    {text: true, human: true},
	"watch":     {text: true, stream: true},
	"send":      {text: true},
	"react":     {text: true},
	"unsend":    {text: true},
	"notes":     {text: true},
	"albums":    {text: true},
	"update":    {text: true},
	"skill":     {text: true},
	"uninstall": {text: true},
}

// formats lists the result representations a caller may receive.
func (s formatSpec) formats() []string {
	out := []string{"json", "jsonl"}
	if s.stream {
		out = []string{"jsonl"}
	}
	if s.text {
		out = append(out, "text")
	}
	if s.human {
		out = append(out, "human")
	}
	return out
}

func (s formatSpec) fieldNames() []string {
	if s.fields == nil {
		return nil
	}
	return jsonFieldNames(s.fields)
}

// jsonFieldNames lists the JSON names of t's fields, embedded structs flattened,
// in the order encoding/json writes them.
func jsonFieldNames(t reflect.Type) []string {
	var out []string
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch {
		case name == "-" || !f.IsExported() && !f.Anonymous:
		case f.Anonymous && name == "":
			out = append(out, jsonFieldNames(f.Type)...)
		case name != "":
			out = append(out, name)
		}
	}
	return out
}

// commandsWith lists, sorted, the commands whose spec has has.
func commandsWith(has func(formatSpec) bool) []string {
	var out []string
	for name, s := range formatSpecs {
		if has(s) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

const fieldsExample = "chat_name,id,sent_at,sender,content"

func humanDescription(cmd string) [2]string {
	switch cmd {
	case "status":
		return [2]string{"Show how current the stored messages are", "顯示本機訊息的更新狀態"}
	case "unread":
		return [2]string{"Show unread counts and the messages available for each chat", "依聊天室顯示未讀數與可讀到的訊息"}
	case "search":
		return [2]string{"Show matches with chat, date, sender and text", "每筆結果顯示聊天室、日期、發言者與內容"}
	default: // read
		return [2]string{"Show messages with date, time, sender and text", "依日期列出時間、發言者與內容"}
	}
}

// flagDocs documents the format flags for 'help <command> --json'.
func (s formatSpec) flagDocs(cmd string) []string {
	out := []string{"--json (the default JSON, chosen explicitly; with --jsonl one value per line; not with --text or --human)"}
	if s.stream {
		out[0] = "--json (stream one JSON object per event, as with --jsonl)"
	} else if cmd == "skill" {
		out[0] = "--json (install and uninstall results; line skill alone prints Markdown)"
	}
	if s.human {
		out = append(out, "--human ("+humanDescription(cmd)[0]+"; uses the help language; cannot combine with --json, --jsonl, --compact, --text or --fields)")
	}
	if s.fields != nil {
		out = append(out, "--fields LIST (comma-separated top-level JSON fields to keep, in that order, e.g. "+s.fieldsExample()+"; the names are in fields; a field a row leaves out stays out; a chosen id or sender_id is given on every row that has one; an unknown name is INVALID_ARGUMENT; works with --jsonl and --out; not with --text or --human)")
	}
	return out
}

func (s formatSpec) fieldsExample() string {
	names := s.fieldNames()
	var ex []string
	for _, f := range strings.Split(fieldsExample, ",") {
		if slices.Contains(names, f) {
			ex = append(ex, f)
		}
	}
	if len(ex) < 2 {
		ex = names[:min(2, len(names))]
	}
	return strings.Join(ex, ",")
}

// humanFlags documents the format flags in the help for people.
func (s formatSpec) humanFlags(cmd string) []humanFlag {
	label := [2]string{"Print JSON (the default)", "輸出 JSON（預設格式）"}
	if s.stream {
		label = [2]string{"Stream one JSON object per event", "每筆事件即時輸出一行 JSON"}
	} else if cmd == "skill" {
		label = [2]string{"Print install or uninstall results as JSON", "以 JSON 輸出安裝或移除結果"}
	}
	out := []humanFlag{{"--json", label}}
	if s.human {
		out = append(out, humanFlag{"--human", humanDescription(cmd)})
	}
	if s.fields != nil {
		out = append(out, humanFlag{"--fields LIST", [2]string{
			"Select JSON fields, e.g. " + s.fieldsExample() + ". All names: line help " + cmd + " --json",
			"選擇 JSON 欄位，例如 " + s.fieldsExample() + "。全部欄位見 line help " + cmd + " --json"}})
	}
	return out
}

// withFormats adds each command's format flags, formats and fields to its
// machine-readable help.
func withFormats(cmds []cmdDoc) []cmdDoc {
	for i, c := range cmds {
		s, ok := formatSpecs[c.Name]
		if !ok {
			continue
		}
		cmds[i].Flags = append(slices.Clone(c.Flags), s.flagDocs(c.Name)...)
		cmds[i].Formats = s.formats()
		cmds[i].Fields = s.fieldNames()
	}
	return cmds
}

// withHumanFormats adds each command's format flags to the help for people.
func withHumanFormats(cmds []humanCmd) []humanCmd {
	for i, c := range cmds {
		if s, ok := formatSpecs[c.name]; ok {
			cmds[i].flags = append(slices.Clone(c.flags), s.humanFlags(c.name)...)
		}
	}
	return cmds
}

// formatsDoc is the sentence the full help's output section gives the format flags.
func formatsDoc() string {
	return "--json explicitly selects the structured result. watch streams JSON Lines. Bare skill prints Markdown and version prints one line. " +
		"--human prints a readable view for people instead (" + strings.Join(commandsWith(func(s formatSpec) bool { return s.human }), ", ") + "). " +
		"--fields LIST keeps only those top-level JSON fields, in that order (" + strings.Join(commandsWith(func(s formatSpec) bool { return s.fields != nil }), ", ") + "). " +
		"Each command's help (formats, fields) says which it takes; a format flag the command does not define, or two that conflict, is INVALID_ARGUMENT before anything runs. --text on a command without a text form prints JSON."
}

// formatFlags defines the format flags of the command fs parses, bound to the
// running command, like globalFlags.
func formatFlags(fs *flag.FlagSet) {
	s, ok := formatSpecs[fs.Name()]
	if !ok {
		return
	}
	rc := active
	if rc == nil {
		rc = &runCtx{}
	}
	fs.BoolVar(&rc.asJSON, "json", rc.asJSON, "")
	if s.human {
		fs.BoolVar(&rc.human, "human", rc.human, "")
	}
	if s.fields != nil {
		fs.Func("fields", "", func(v string) error {
			rc.fieldsArg, rc.fieldsGiven = v, true
			return nil
		})
	}
}

// checkFormat refuses format flags that conflict and unknown --fields names,
// after parsing and before the command does anything.
func (rc *runCtx) checkFormat(cmd string) error {
	s, ok := formatSpecs[cmd]
	if !ok {
		return nil
	}
	switch {
	case rc.asJSON && rc.text:
		return invalid("--json and --text cannot be combined; pick one output format")
	case rc.human && (rc.asJSON || rc.jsonl || rc.compact || rc.text):
		return invalid("--human is a view for people and cannot be combined with --json, --jsonl, --compact or --text")
	case rc.fieldsGiven && (rc.text || rc.human):
		return invalid("--fields selects JSON fields and cannot be combined with --text or --human")
	case !rc.fieldsGiven:
		return nil
	}
	names := s.fieldNames()
	rc.fields = nil
	for _, f := range strings.Split(rc.fieldsArg, ",") {
		f = strings.TrimSpace(f)
		switch {
		case f == "":
			return invalid("--fields needs comma-separated field names, e.g. --fields " + s.fieldsExample() + " (fields of " + cmd + ": " + strings.Join(names, ", ") + ")")
		case !slices.Contains(names, f):
			en, _ := didYouMean(f, names, func(s string) string { return s })
			return invalid("--fields: " + cmd + " has no field " + strconv.Quote(f) + en + " (fields of " + cmd + ": " + strings.Join(names, ", ") + ")")
		case slices.Contains(rc.fields, f):
			return invalid("--fields names " + f + " more than once")
		}
		rc.fields = append(rc.fields, f)
	}
	return nil
}

// selects reports whether --fields keeps field f.
func (rc *runCtx) selects(f string) bool { return slices.Contains(rc.fields, f) }

// fieldValue is one selected field and its JSON as the row encodes it.
type fieldValue struct {
	name string
	raw  json.RawMessage
}

// fieldRow is a row cut down to the --fields, in their order.
type fieldRow []fieldValue

func (r fieldRow) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range r {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Quote(f.name))
		b.WriteByte(':')
		b.Write(f.raw)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// selectFields encodes each row as the command always does and keeps the
// fields asked for, so types, nesting, times and omitted fields stay the same.
func selectFields[T any](v []T, fields []string) ([]fieldRow, error) {
	out := make([]fieldRow, len(v))
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	for i := range v {
		b.Reset()
		if err := enc.Encode(v[i]); err != nil {
			return nil, err
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b.Bytes(), &m); err != nil {
			return nil, err
		}
		row := fieldRow{}
		for _, f := range fields {
			if raw, ok := m[f]; ok {
				row = append(row, fieldValue{f, raw})
			}
		}
		out[i] = row
	}
	return out, nil
}

// emitList prints a list as JSON, cut down to --fields when given.
func emitList[T any](rc *runCtx, v []T) int {
	if rc.fields == nil {
		return rc.emit(list(v))
	}
	rows, err := selectFields(v, rc.fields)
	if err != nil {
		return rc.fail(err)
	}
	return rc.emit(rows)
}
