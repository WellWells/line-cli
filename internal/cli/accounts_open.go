package cli

// The open edition reads LINE for PC only: it has no --account, and every
// command reads the one source there is.

import (
	"flag"

	"github.com/WellWells/line-cli/internal/line"
)

func (rc *runCtx) accountFlag(*flag.FlagSet) {}

// accountHint is empty: this edition has no --account.
func accountHint(string) [2]string { return [2]string{} }

func (rc *runCtx) leaveAccount() {}

func (rc *runCtx) applyAccount() error { return nil }

func preferPC() {}

func signInToSend(bool) {}

// knownAccounts is empty: LINE for PC is the one source there is.
var knownAccounts = func() []accountRow { return nil }

// accountRow is one account of line status, which this edition does not list.
type accountRow struct{}

func (rc *runCtx) humanAccounts([]accountRow, lang) {}

func (rc *runCtx) allAccounts() bool { return false }

// readRows runs read on LINE for PC's data.
func readRows[T any](rc *runCtx, read func(r *line.Reader) ([]T, error), _ func(*T, string)) ([]T, error) {
	var rows []T
	err := rc.withReader(func(r *line.Reader) (e error) {
		rows, e = read(r)
		return
	})
	return rows, err
}
