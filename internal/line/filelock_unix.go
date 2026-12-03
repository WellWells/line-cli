//go:build !windows

package line

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
)

// lockFile takes an exclusive lock on path, and lockFileShared a shared one,
// waiting up to 10 s. They are flock locks: each open of the file holds its own,
// so two in one process exclude each other as two processes do, and the system
// releases a lock when its file closes or the process dies.
func lockFile(path string) (func(), error) {
	return lockFileWithFlags(path, unix.LOCK_EX)
}

func lockFileShared(path string) (func(), error) {
	return lockFileWithFlags(path, unix.LOCK_SH)
}

func lockFileWithFlags(path string, how int) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	fd := int(f.Fd())
	deadline := time.Now().Add(lockPatience)
	for {
		err := unix.Flock(fd, how|unix.LOCK_NB)
		if err == nil {
			return func() {
				unix.Flock(fd, unix.LOCK_UN)
				f.Close()
			}, nil
		}
		if busy := errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EINTR); !busy || time.Now().After(deadline) {
			f.Close()
			return nil, err
		}
		time.Sleep(20 * time.Millisecond)
	}
}
