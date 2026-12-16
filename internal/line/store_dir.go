package line

import (
	"os"
	"path/filepath"
	"time"
)

// storeDir is the folder line-cli keeps its own files in: %LOCALAPPDATA%\linecli
// on Windows and ~/Library/Application Support/linecli on macOS. LOCALAPPDATA,
// when set, is the base on every system, so tests can move the folder.
func storeDir() string {
	la := os.Getenv("LOCALAPPDATA")
	if la == "" {
		la, _ = os.UserConfigDir()
	}
	return filepath.Join(la, "linecli")
}

// lockPatience is how long taking a file lock waits for another holder;
// tests shorten it.
var lockPatience = 10 * time.Second

// StoreDir is the folder line-cli keeps its own files in.
func StoreDir() string { return storeDir() }

// DefaultMediaDir and DefaultDownloadDir are where preview and download write
// decrypted media and files when no --out directory is given.
func DefaultMediaDir() string    { return filepath.Join(storeDir(), "media") }
func DefaultDownloadDir() string { return filepath.Join(storeDir(), "downloads") }

// writeFileAtomic writes b to a temporary file next to path and renames it into
// place, so a concurrent reader sees either the old file or the complete new one.
func writeFileAtomic(path string, b []byte) error {
	tmp, err := writeTempBeside(path, b)
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// writeTempBeside writes b to a temporary file next to path and names it.
func writeTempBeside(path string, b []byte) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return "", err
	}
	tmp := f.Name()
	_, err = f.Write(b)
	if err == nil {
		// A power cut after the rename must not leave an empty file.
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	return tmp, nil
}
