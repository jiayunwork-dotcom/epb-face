package cli

import (
	"fmt"
	"io"

	"epb-face/internal/face"
)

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
		res = face.Result{Name: params.Name}
		err = nil
	}

	if jsonOut {
		return RenderJSON(stdout, res)
	}
	if err != nil {
		return err
	}
	return RenderResult(stdout, params, res)
}
