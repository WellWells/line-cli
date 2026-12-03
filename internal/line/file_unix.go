//go:build !windows

package line

import "os"

// openShared opens a database file for reading. Unlike Windows, macOS never
// stops another program from writing, renaming or deleting a file that is open.
func openShared(path string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, &Error{Code: ErrDBAccess, Message: "cannot open the database file"}
	}
	return f, nil
}
