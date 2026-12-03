//go:build !windows

package cli

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// noPromptEnv are set when CI or an AI agent runs a command: nobody is there
// to answer a checklist.
var noPromptEnv = []string{"CI", "CLAUDECODE", "AI_AGENT", "CURSOR_AGENT", "GEMINI_CLI"}

// canPrompt reports whether a person can answer the checklist: standard input
// is a terminal, and neither CI nor an AI agent runs the command. A variable so
// tests can choose.
var canPrompt = func() bool {
	for _, k := range noPromptEnv {
		if os.Getenv(k) != "" {
			return false
		}
	}
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// runPicker shows p on the terminal until the person confirms or skips, and
// reports which. It draws on /dev/tty, the terminal itself, so it works while
// standard output goes to a pipe (the install script reads the result there).
// A variable so tests can answer for a person.
var runPicker = func(p *picker, l lang) (bool, error) {
	in := int(os.Stdin.Fd())
	out, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return false, err
	}
	defer out.Close()
	// Keys one at a time, not echoed, arrows as escape sequences, Enter as
	// CR and Ctrl+C as a key rather than a signal, as on Windows.
	state, err := term.MakeRaw(in)
	if err != nil {
		return false, err
	}
	defer term.Restore(in, state)

	fmt.Fprint(out, "\x1b[?25l") // hide the cursor
	defer fmt.Fprint(out, "\x1b[?25h")
	drawn := 0
	draw := func() {
		var b strings.Builder
		if drawn > 0 {
			fmt.Fprintf(&b, "\x1b[%dF", drawn) // back to the first line drawn
		}
		b.WriteString("\x1b[J") // and clear from there down
		width, _, err := term.GetSize(int(out.Fd()))
		if err != nil {
			width = 0
		}
		lines := p.render(l, width)
		for _, s := range lines {
			b.WriteString(s + "\r\n")
		}
		drawn = len(lines)
		fmt.Fprint(out, b.String())
	}
	draw()
	buf := make([]byte, 64)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return false, err
		}
		for _, k := range parseKeys(string(buf[:n])) {
			if done, ok := p.handle(k); done {
				draw()
				return ok, nil
			}
		}
		draw()
	}
}
