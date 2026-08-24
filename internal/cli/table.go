package cli

import (
	"fmt"
	"io"
	"strings"

	"epb-face/internal/face"
)

// RenderSweep prints a response table with aligned numeric columns.
// The first row is the header; the remaining rows come from the sweep.
func RenderSweep(w io.Writer, rows []face.SweepRow) error {
	headers := []string{"case", "sigma_a kPa", "u kPa", "lower kPa", "upper kPa"}
	cells := make([][]string, 0, len(rows)+1)
	cells = append(cells, headers)
	for _, r := range rows {
		cells = append(cells, []string{
			r.Label,
			formatKpa(r.ActiveKPa),
			formatKpa(r.WaterKPa),
			formatKpa(r.LowerKPa),
			formatKpa(r.UpperKPa),
		})
	}

	widths := make([]int, len(headers))
	for _, row := range cells {
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	var buf strings.Builder
	for _, row := range cells {
		for i, cell := range row {
			if i > 0 {
				buf.WriteString("  ")
			}
			buf.WriteString(padRight(cell, widths[i]))
		}
		buf.WriteString("\n")
	}
	_, err := io.WriteString(w, buf.String())
	return err
}

// formatKpa renders a pressure with two decimals.
func formatKpa(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

// padRight pads s to the given width with spaces on the right.
func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
