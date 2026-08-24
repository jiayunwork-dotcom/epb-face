package face

import (
	"fmt"

	"epb-face/internal/soil"
)

// Line is one labelled row of the terminal report.
type Line struct {
	// Label is the short name printed on the left.
	Label string
	// Value is the already-formatted value printed on the right.
	Value string
}

// ReportLines converts a Result into the labelled rows shown by the
// pressure subcommand. The soil facts come from internal/soil, the rest
// from the Result itself.
func (r Result) ReportLines() []Line {
	lines := []Line{
		{Label: "case", Value: r.Name},
		{Label: "Ka", Value: fmt.Sprintf("%.4f", r.Ka)},
		{Label: "Kp", Value: fmt.Sprintf("%.4f", r.Kp)},
		{Label: "active sigma_a", Value: fmt.Sprintf("%.2f kPa", r.ActiveKPa)},
		{Label: "passive sigma_p", Value: fmt.Sprintf("%.2f kPa", r.PassiveKPa)},
		{Label: "water u", Value: fmt.Sprintf("%.2f kPa", r.WaterKPa)},
		{Label: "safety margin", Value: fmt.Sprintf("%.2f kPa", r.MarginKpa)},
		{Label: "recommended range", Value: fmt.Sprintf("%.2f .. %.2f kPa", r.LowerKPa, r.UpperKPa)},
	}
	if r.SelfSupporting() {
		lines = append(lines, Line{
			Label: "note",
			Value: "cohesion alone holds the face; lower bound floors at zero",
		})
	}
	return lines
}

// ReportLinesWithSoil prefixes the soil geometry facts (overburden,
// diameter, friction angle and soil class) to the report lines.
func (r Result) ReportLinesWithSoil(g soil.Geometry, p soil.SoilParams) []Line {
	out := make([]Line, 0, 8)
	for _, row := range soil.SummaryRows(g, p) {
		label, value := splitRow(row)
		out = append(out, Line{Label: label, Value: value})
	}
	return append(out, r.ReportLines()...)
}

// splitRow converts a "label: value" summary row into a Line.
func splitRow(row string) (string, string) {
	for i := 0; i+1 < len(row); i++ {
		if row[i] == ':' {
			return row[:i], row[i+2:]
		}
	}
	return row, ""
}
