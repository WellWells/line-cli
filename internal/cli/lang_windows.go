package cli

import "golang.org/x/sys/windows"

// systemLanguages lists the user's Windows display languages, preferred first.
func systemLanguages() []string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil {
		return nil
	}
	return langs
}
