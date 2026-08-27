package cli

import (
	"fmt"
	"io"
)

const (
	ExitOK    = 0
	ExitError = 1
	ExitUsage = 2
)

func Dispatch(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "epb-face: missing subcommand")
		fmt.Fprint(stderr, Usage())
		return ExitUsage
	}

	switch args[0] {
	case "pressure":
		if err := RunPressure(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "epb-face pressure: %v\n", err)
			return ExitError
		}
		return ExitOK
	case "cross":
		if err := RunCross(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "epb-face cross: %v\n", err)
			return ExitError
		}
		return ExitOK
	case "sweep":
		if err := RunSweep(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "epb-face sweep: %v\n", err)
			return ExitError
		}
		return ExitOK
	case "serve":
		if err := RunServe(args[1:]); err != nil {
			fmt.Fprintf(stderr, "epb-face serve: %v\n", err)
			return ExitError
		}
		return ExitOK
	case "version", "-v", "--version":
		fmt.Fprintln(stdout, Version())
		return ExitOK
	case "help", "-h", "--help":
		fmt.Fprint(stdout, Usage())
		return ExitOK
	default:
		fmt.Fprintf(stderr, "epb-face: unknown subcommand %q\n", args[0])
		fmt.Fprint(stderr, Usage())
		return ExitUsage
	}
}
