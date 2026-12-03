//go:build !windows

package line

// LINE for PC mode, reading the LINE app's own database with the key found in
// LINE's memory, exists on Windows only (desktop_windows.go). It is not built
// here: macOS keeps other programs out of the LINE app's memory, and line-cli
// signs in as itself instead. These stand in for that mode and say so.

// errDesktopUnsupported is what every LINE for PC feature returns here.
// The open edition reads that data only.
var errDesktopUnsupported = &Error{Code: ErrUnsupportedPlatform, Message: desktopUnsupported()}

func desktopUnsupported() string {
	if Edition == "open" {
		return "this open build of line-cli reads LINE for Windows data, which this system does not have"
	}
	return "reading the LINE app's own data (LINE for PC mode) works on Windows only; on this system line-cli signs in as itself: 'line login qr' (scan with LINE on your phone) or 'line login ADDRESS' (email and password)"
}

// Open would open LINE for PC's database.
func Open(func(string), bool) (*DB, error) { return nil, errDesktopUnsupported }

// UsePC would check that LINE for PC's data can be read.
func UsePC(func(string)) error { return errDesktopUnsupported }

// Forget would delete LINE for PC's cached database key; none is kept here.
func Forget() error { return errDesktopUnsupported }

func (scanProvider) Init(func(string)) error { return errDesktopUnsupported }

func (scanProvider) Status() (*Status, error) { return nil, errDesktopUnsupported }

// LineRunning reports whether LINE for PC runs: never here.
func LineRunning() (bool, error) { return false, nil }

// StoppedDataAsOf dates LINE for PC's data when LINE is not running: there is
// none here.
func StoppedDataAsOf() string { return "" }

// hasPCData reports whether LINE for PC's data is on this computer: never here.
func hasPCData() bool { return false }

// whenLineReady runs scan once: there is no LINE app here to start or wait for.
func whenLineReady[T any](scan func() (T, error), _ bool, _ func(string)) (T, error) {
	return scan()
}
