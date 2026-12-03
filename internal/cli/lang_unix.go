//go:build !windows

package cli

import "os/exec"

// systemLanguages lists the user's macOS languages, preferred first, from
// System Settings > General > Language & Region.
func systemLanguages() []string {
	out, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return nil
	}
	return parseAppleLanguages(string(out))
}
