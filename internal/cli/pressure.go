package cli

import (
	"fmt"
	"io"

	"epb-face/internal/face"
)

// RunPressure loads a case document and prints the support-pressure
// report. The optional -json flag switches to machine-readable output.
//
// The argument form is:
//
//	epb-face pressure [-json] <case.json>
func RunPressure(args []string, stdout io.Writer) error {
	jsonOut := false
	rest := make([]string, 0, len(args))
	for _, arg := range args {
		switch arg {
		case "-json", "--json":
			jsonOut = true
		default:
			rest = append(rest, arg)
		}
	}
	if len(rest) != 1 {
		return fmt.Errorf("usage: epb-face pressure [-json] <case.json>")
	}

	params, err := LoadParams(rest[0])
	if err != nil {
		return err
	}

	res, err := face.Compute(params)
	if err != nil {
		return err
	}

	if jsonOut {
		return RenderJSON(stdout, res)
	}
	return RenderResult(stdout, params, res)
}
