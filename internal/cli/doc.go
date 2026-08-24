// Package cli wires the epb-face subcommands to the calculation kernels.
//
// The package owns everything that touches the outside world: argument
// parsing, JSON loading, terminal formatting and exit-code handling.
// No physics lives here; the pressure numbers always come from
// internal/face, which in turn calls internal/soil and internal/hydro.
//
// Two subcommands are exposed:
//
//	pressure <case.json> [-json]   print the support-pressure report
//	cross    <case.json>           verify the model cross-rule invariants
//
// plus the conventional version and help subcommands.
package cli
