package cli

import (
	"fmt"
	"io"

	"github.com/yjones-coder/cmdflat-app/internal/flatten"
)

const maxInputBytes = 1048576

// HelpText overrides the default CLI-only help output when non-empty.
var HelpText string

const helpText = `cmdflat flattens a multi-line shell command into one line.

Usage:
  cmdflat flatten [command]   Flatten a command from an argument, or from stdin
  cmdflat --help              Show this help

This build is the command-line tool. It needs no GUI libraries.
To open the window, install a release binary from
https://github.com/yjones-coder/cmdflat-app/releases
`

func effectiveHelpText() string {
	if HelpText != "" {
		return HelpText
	}
	return helpText
}

// Run executes the cmdflat command-line interface and returns the exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, effectiveHelpText())
		return 2
	}

	switch args[0] {
	case "--help", "-h":
		fmt.Fprint(stdout, effectiveHelpText())
		return 0
	case "flatten":
		return runFlatten(args[1:], stdin, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "cmdflat: unknown command %s\n%s", args[0], effectiveHelpText())
		return 2
	}
}

func runFlatten(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, effectiveHelpText())
		return 0
	}
	if len(args) > 1 {
		fmt.Fprintln(stderr, "cmdflat flatten: pass one argument, or pipe stdin")
		return 2
	}

	var src string
	if len(args) == 1 {
		src = args[0]
		if len(src) > maxInputBytes {
			fmt.Fprintln(stderr, "cmdflat flatten: input is larger than 1 MiB")
			return 2
		}
	} else {
		data, err := io.ReadAll(io.LimitReader(stdin, maxInputBytes+1))
		if err != nil {
			fmt.Fprintf(stderr, "cmdflat flatten: %v\n", err)
			return 1
		}
		if len(data) > maxInputBytes {
			fmt.Fprintln(stderr, "cmdflat flatten: input is larger than 1 MiB")
			return 2
		}
		src = string(data)
	}

	out, err := flatten.Flatten(src)
	if err != nil {
		fmt.Fprintf(stderr, "cmdflat flatten: %v\n", err)
		return 1
	}
	if out == "" {
		return 0
	}
	fmt.Fprintln(stdout, out)
	return 0
}
