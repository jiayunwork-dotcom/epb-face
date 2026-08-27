package cli

import (
	"fmt"
	"io"

	"epb-face/internal/face"
)

func RunCross(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: epb-face cross <case.json>")
	}

	params, err := LoadParams(args[0])
	if err != nil {
		return err
	}

	reports, err := face.RunAll(params)
	if err != nil {
		return err
	}

	for _, rep := range reports {
		status := "ok"
		if !rep.Pass {
			status = "broken"
		}
		fmt.Fprintf(stdout, "%-18s [%s] %s\n", rep.Rule, status, rep.Message)
	}
	return nil
}
