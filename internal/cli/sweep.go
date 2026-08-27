package cli

import (
	"fmt"
	"io"

	"epb-face/internal/face"
)

func RunSweep(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: epb-face sweep <case.json>")
	}

	params, err := LoadParams(args[0])
	if err != nil {
		return err
	}

	coverRows, err := face.CoverSweepRows(params, []float64{1, 1.5, 2})
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, "response to overburden:")
	if err := RenderSweep(stdout, coverRows); err != nil {
		return err
	}

	phiRows, err := face.PhiSweepRows(params, []float64{20, 30, 35})
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, "response to friction angle:")
	if err := RenderSweep(stdout, phiRows); err != nil {
		return err
	}

	waterRows, err := face.WaterHeadSweepRows(params, []float64{0, 1, 3})
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, "response to water head above the face:")
	if err := RenderSweep(stdout, waterRows); err != nil {
		return err
	}

	return nil
}
