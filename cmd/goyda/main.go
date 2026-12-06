package main

import (
	"fmt"
	"io"
	"os"

	"github.com/supanygga/goyda"
)

const (
	usage = "usage: goyda [file.gyd | -]   (no arguments in a terminal: the REPL)"
	hint  = "goyda: reading the program from stdin; finish with Ctrl+Z, Enter (Ctrl+D on Linux/macOS)"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, isTerminal(os.Stdin)))
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// run is main without the process, so it can be tested; interactive means stdin is a terminal.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, interactive bool) int {
	if len(args) > 1 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if len(args) == 0 && interactive {
		runREPL(stdin, stdout, stderr)
		return 0
	}

	var src []byte
	var err error
	if len(args) == 0 || args[0] == "-" {
		if interactive {
			fmt.Fprintln(stderr, hint)
		}
		src, err = io.ReadAll(stdin)
	} else {
		src, err = os.ReadFile(args[0])
	}
	if err != nil {
		fmt.Fprintln(stderr, "goyda:", err)
		return 2
	}

	g := &goyda.Interpreter{Stdin: stdin, Stdout: stdout, Stderr: stderr}
	if err := g.Run(string(src)); err != nil {
		return 1 // Run has written the errors to stderr
	}
	return 0
}
