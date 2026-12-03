package cli

import "github.com/WellWells/line-cli/internal/line"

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

// byEdition is full in the official build and open in the open edition.
func byEdition[T any](full, open T) T {
	if edition == "open" {
		return open
	}
	return full
}
