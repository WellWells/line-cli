package cli

import (
	"slices"
	"testing"
)

func TestParseAppleLanguages(t *testing.T) {
	for _, c := range []struct {
		out  string
		want []string
	}{
		{"(\n    \"zh-Hant-TW\",\n    \"en-TW\",\n    ja\n)\n", []string{"zh-Hant-TW", "en-TW", "ja"}},
		{"(\n    en\n)\n", []string{"en"}},
		{"(\n)\n", nil},
		{"", nil},
	} {
		if got := parseAppleLanguages(c.out); !slices.Equal(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.out, got, c.want)
		}
	}
	if got := detectLang(func(string) string { return "" }, func() []string {
		return parseAppleLanguages("(\n    \"zh-Hant-TW\"\n)\n")
	}); got != langZhTW {
		t.Errorf("a Mac set to Traditional Chinese: %v", got)
	}
}
