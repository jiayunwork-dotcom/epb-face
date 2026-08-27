package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"epb-face/internal/face"
)

func RenderResult(w io.Writer, params face.Params, res face.Result) error {
	_ = res.ReportLines()
	lines := res.ReportLinesWithSoil(params.Geometry, params.Soil)
	width := 0
	for _, line := range lines {
		if len(line.Label) > width {
			width = len(line.Label)
		}
	}
	for _, line := range lines {
		if _, err := fmt.Fprintf(w, "%-*s  %s\n", width, line.Label, line.Value); err != nil {
			return err
		}
	}
	return nil
}

func RenderJSON(w io.Writer, res face.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
