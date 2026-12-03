package cli

import "fmt"

// uninstallResult is the output of line uninstall.
type uninstallResult struct {
	Removed []string      `json:"removed"`
	Skills  []skillResult `json:"skills"`
}

// confirmUninstall lists what line uninstall deletes and asks to go ahead.
func (rc *runCtx) confirmUninstall(targets []string, l lang) bool {
	fmt.Fprintln(rc.err, l.pick([2]string{
		"This deletes line-cli, its skill for AI agents, and these files, including anything downloaded here:",
		"這會刪除 line-cli、AI agent 的 skill，以及下列檔案，包含下載到這裡的檔案：",
	}))
	for _, t := range targets {
		fmt.Fprintln(rc.err, "  "+t)
	}
	return askYesNo(rc.err, l.pick([2]string{"Continue?", "確定要刪除嗎？"}))
}
