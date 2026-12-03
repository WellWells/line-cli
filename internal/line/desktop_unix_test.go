//go:build !windows

package line

import (
	"errors"
	"testing"
)

// LINE for PC mode is not built here: every way into it says so.
func TestDesktopModeUnsupported(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	check := func(what string, err error) {
		t.Helper()
		var le *Error
		if !errors.As(err, &le) || le.Code != ErrUnsupportedPlatform {
			t.Errorf("%s: %v", what, err)
		}
	}
	_, err := Open(nil, false)
	check("Open", err)
	check("UsePC", UsePC(nil))
	check("Forget", Forget())
	check("Init", scanProvider{}.Init(nil))
	_, err = scanProvider{}.Status()
	check("Status", err)
	if running, err := LineRunning(); running || err != nil {
		t.Errorf("LineRunning: %v %v", running, err)
	}
	if hasPCData() || StoppedDataAsOf() != "" {
		t.Error("LINE for PC data reported")
	}
}
