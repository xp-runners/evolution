// Command stty implements the size query for XP Runners on Windows.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/xp-runners/evolution/internal/version"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, terminalSize))
}

func run(args []string, out, stderr io.Writer, size func() (cols, lines int)) int {
	if len(args) == 1 {
		switch args[0] {
		case "size":
			cols, lines := size()
			fmt.Fprintln(out, lines, cols)
			return 0
		case "--version":
			fmt.Fprintln(out, "xp-runners", version.Number)
			return 0
		}
	}
	fmt.Fprintln(stderr, "usage: stty size | --version")
	return 1
}

func terminalSize() (cols, lines int) {
	// Output may be redirected when a caller captures stty size.
	for _, f := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
		if cols, lines := windowSize(f); cols > 0 && lines > 0 {
			return cols, lines
		}
	}
	if f, err := os.Open(consoleDevice); err == nil {
		defer f.Close()
		return windowSize(f)
	}
	return 0, 0
}
