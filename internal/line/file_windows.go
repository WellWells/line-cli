package line

import (
	"os"

	"golang.org/x/sys/windows"
)

// openShared opens a database file for reading while LINE (or line-cli's own
// writer) keeps it open, may write to it and may replace it.
func openShared(path string) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &Error{Code: ErrDBAccess, Message: "cannot open LINE database file"}
	}
	return os.NewFile(uintptr(h), path), nil
}
