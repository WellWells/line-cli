//go:build !windows

package line

import (
	"path/filepath"
	"testing"
	"time"
)

func TestFileLocks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "x.lock")
	r1, err := lockFileShared(path)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := lockFileShared(path)
	if err != nil {
		t.Fatal("two shared locks exclude each other:", err)
	}
	got := make(chan time.Time)
	go func() {
		release, err := lockFile(path)
		if err != nil {
			t.Error(err)
			close(got)
			return
		}
		got <- time.Now()
		release()
	}()
	time.Sleep(150 * time.Millisecond)
	freed := time.Now()
	r1()
	r2()
	select {
	case at, ok := <-got:
		if ok && at.Before(freed) {
			t.Fatal("the exclusive lock was taken while shared ones were held")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the exclusive lock was not taken after the shared ones were released")
	}
}
