package cli

import "github.com/WellWells/line-cli/internal/line"

// getStatus is line.GetStatus; tests swap it out.
var getStatus = line.GetStatus

// statusView is what line status prints.
type statusView struct {
	line.Status
	// Accounts are the accounts line-cli knows, as line accounts lists them.
	Accounts []accountRow `json:"accounts,omitempty"`
}

func (rc *runCtx) status(args []string) int {
	fs := newFlags("status")
	if err := parseArgs(fs, args); err != nil {
		return rc.fail(err)
	}
	if fs.NArg() > 0 {
		return rc.fail(invalid("status takes no arguments"))
	}
	s, err := getStatus()
	if err != nil {
		return rc.fail(err)
	}
	v := statusView{Status: *s, Accounts: knownAccounts()}
	if rc.human {
		return rc.humanStatus(v)
	}
	return rc.emit(v)
}

var stoppedDataAsOf = line.StoppedDataAsOf

// noteLineStopped warns that the local data stops at LINE's last run and
// remembers it in rc.dataAsOf.
func (rc *runCtx) noteLineStopped() {
	if rc.dataAsOf = stoppedDataAsOf(); rc.dataAsOf != "" {
		rc.notify("note: LINE is not running; data is as of " + rc.dataAsOf)
	}
}
