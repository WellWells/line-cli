package cli

import (
	"slices"
	"strings"

	"github.com/WellWells/line-cli/internal/line"
)

// The help is shared by both editions. The official build adds its own
// sign-in, accounts and polls: their files register their entries here. The
// open edition reads LINE for PC only and lists none of them.

// buildDocs are help entries for agents, each list after the entry it names.
var buildDocs = map[string]func() []cmdDoc{}

// buildHuman are help entries for people, each list after the entry it names.
var buildHuman = map[string]func() []humanCmd{}

// buildErrorDocs are error codes, each list after the code it names.
var buildErrorDocs = map[line.ErrorCode][]errorDoc{}

// buildGlobal are global flags with their docs, after the shared ones.
var buildGlobal []globalFlag

type errorDoc struct {
	code line.ErrorCode
	doc  string
}

type globalFlag struct{ flag, doc string }

// withBuildEntries returns list with each name's registered entries after it.
func withBuildEntries[T any, K comparable](list []T, key func(T) K, more func(K) []T) []T {
	out := make([]T, 0, len(list))
	for _, e := range list {
		out = append(out, e)
		out = append(out, more(key(e))...)
	}
	return out
}

func withBuildDocs(list []cmdDoc) []cmdDoc {
	return withBuildEntries(list, func(d cmdDoc) string { return d.Name }, func(name string) []cmdDoc {
		if f := buildDocs[name]; f != nil {
			return f()
		}
		return nil
	})
}

func withBuildHuman(list []humanCmd) []humanCmd {
	return withBuildEntries(list, func(c humanCmd) string { return c.name }, func(name string) []humanCmd {
		if f := buildHuman[name]; f != nil {
			return f()
		}
		return nil
	})
}

// inFull is s in the official build and "" in the open edition: words about
// what only the official build has.
func inFull(s string) string {
	if edition == "open" {
		return ""
	}
	return s
}

// fullOnly is list in the official build and nothing in the open edition.
func fullOnly(list ...string) []string {
	if edition == "open" {
		return nil
	}
	return list
}

// fetchesOnline are the reading commands that also ask LINE's server in the
// official build.
var fetchesOnline = map[string]bool{"read": true, "unread": true, "members": true, "search": true, "preview": true}

// openCommandNote says, in an open build, what the help of the command name
// describes that this build cannot do. Empty in the official build.
func openCommandNote(name string) string {
	if edition != "open" {
		return ""
	}
	for _, c := range humanCmds() {
		if c.name == name && c.officialOnly() {
			return "This command is not available in this open build, --dry-run included: it needs the official prebuilt line-cli, which this entry describes."
		}
	}
	if fetchesOnline[name] {
		return "This open build reads only what LINE for PC has stored on this PC. What this entry says about LINE's server (missing open-chat messages, thread replies, member lookups, thumbnails) needs the official prebuilt line-cli."
	}
	return ""
}

// withOpenNotes sets every entry's note for this build.
func withOpenNotes(list []cmdDoc) []cmdDoc {
	for i := range list {
		list[i].Note = openCommandNote(list[i].Name)
	}
	return list
}

// withOpenRecipeNotes marks, in an open build, each recipe step that runs a
// command this build does not have.
func withOpenRecipeNotes(list []recipe) []recipe {
	if edition != "open" {
		return list
	}
	var missing []string
	for _, c := range humanCmds() {
		if c.officialOnly() {
			missing = append(missing, "line "+c.name+" ")
		}
	}
	for i, r := range list {
		steps := slices.Clone(r.Steps)
		for j, step := range steps {
			if slices.ContainsFunc(missing, func(m string) bool { return strings.Contains(step, m) }) {
				steps[j] = "[official prebuilt line-cli only] " + step
			}
		}
		list[i].Steps = steps
	}
	return list
}

// byEdition is full in the official build and open in the open edition.
func byEdition[T any](full, open T) T {
	if edition == "open" {
		return open
	}
	return full
}

// sameAccount tells a check after a write to read the account that wrote.
func sameAccount() string { return inFull(" with the same --account") }
