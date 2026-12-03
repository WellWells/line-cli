//go:build !windows

package line

// blockedByFirewall reports a connection the system refused before it was
// made. macOS has no such refusal to tell apart: its firewall only filters
// incoming connections, and other filters fail like any network error.
func blockedByFirewall(error) bool { return false }

// firewallHint is never shown here; see blockedByFirewall.
func firewallHint() string { return "" }
