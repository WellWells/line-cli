package line

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
)

// lockFile takes an exclusive lock on path, and lockFileShared a shared one,
// waiting up to 10 s. Windows releases a lock when its handle closes or the
// process dies.
func lockFile(path string) (func(), error) {
	return lockFileWithFlags(path, windows.LOCKFILE_EXCLUSIVE_LOCK, lockPatience)
}

func lockFileShared(path string) (func(), error) {
	return lockFileWithFlags(path, 0, lockPatience)
}

// tryLockFile is lockFile without waiting. held: another has the lock.
func tryLockFile(path string) (unlock func(), held bool, err error) {
	unlock, err = lockFileWithFlags(path, windows.LOCKFILE_EXCLUSIVE_LOCK, 0)
	return unlock, errors.Is(err, windows.ERROR_LOCK_VIOLATION), err
}

func lockFileWithFlags(path string, flags uint32, patience time.Duration) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	h := windows.Handle(f.Fd())
	deadline := time.Now().Add(patience)
	for {
		ol := new(windows.Overlapped)
		err := windows.LockFileEx(h, flags|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, ol)
		if err == nil {
			return func() {
				windows.UnlockFileEx(h, 0, 1, 0, ol)
				f.Close()
			}, nil
		}
		if !errors.Is(err, windows.ERROR_LOCK_VIOLATION) || time.Now().After(deadline) {
			f.Close()
			return nil, err
		}
		time.Sleep(20 * time.Millisecond)
	}
}
