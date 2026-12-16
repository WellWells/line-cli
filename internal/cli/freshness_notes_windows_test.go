package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// With no cached key, status must report key_cached:false and stop there
// rather than scan LINE's memory.
func TestStatusWithoutCachedKey(t *testing.T) {
	la := t.TempDir()
	t.Setenv("LOCALAPPDATA", la)
	t.Setenv("USERPROFILE", t.TempDir())
	dir := filepath.Join(la, "LINE", "Data", "db")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fake.edb"), bytes.Repeat([]byte{0x5a}, 8192), 0o600); err != nil {
		t.Fatal(err)
	}
	rc, out := runCLI("status")
	var s map[string]any
	if rc != 0 || json.Unmarshal(out, &s) != nil {
		t.Fatalf("rc=%d out=%s", rc, out)
	}
	if s["key_cached"] != false || s["db_size_bytes"] != float64(8192) || s["db_modified_at"] == "" || s["note"] == "" {
		t.Errorf("status %v", s)
	}
	if _, ok := s["line_running"].(bool); !ok {
		t.Error("line_running missing")
	}
	for _, k := range []string{"newest_message_at", "oldest_message_at", "stale_chats", "wal_modified_at"} {
		if _, ok := s[k]; ok {
			t.Errorf("%s present without a cached key or WAL", k)
		}
	}
	if _, err := os.Stat(filepath.Join(la, "linecli")); !os.IsNotExist(err) {
		t.Error("status created the key store")
	}
}
