// Command epb-face is a shield tunnel face support pressure calculator.
//
// Usage:
//
//	epb-face pressure example/clay-12m.json
//
// The pressure subcommand reads a JSON case document and prints the
// Rankine active earth pressure, the pore-water pressure acting on the
// excavation face, and the recommended support range. The cross
// subcommand re-checks the model invariants described in the README.
//
// All calculation logic lives under internal/; this file only wires the
// command line to the internal/cli dispatcher.
package main

import (
	"os"

	"epb-face/internal/cli"
)

func main() {
	os.Exit(cli.Dispatch(os.Args[1:], os.Stdout, os.Stderr))
}
