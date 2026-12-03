package cli

// The open edition reads LINE for PC only: it has no --account, and every
// command reads the one source there is.

import (
	"flag"

	"github.com/WellWells/line-cli/internal/line"
)

func (rc *runCtx) accountFlag(*flag.FlagSet) {}

func (rc *runCtx) leaveAccount() {}

func (rc *runCtx) applyAccount() error { return nil }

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
