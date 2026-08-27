package face

import (
	"fmt"

	"epb-face/internal/soil"
)

type Line struct {
	Label string
	Value string
}

func (r Result) ReportLines() []Line {
	var labels map[string]string
	labels["case"] = r.Name
	labels["Ka"] = fmt.Sprintf("%.4f", r.Ka)
	labels["Kp"] = fmt.Sprintf("%.4f", r.Kp)
	labels["active sigma_a"] = fmt.Sprintf("%.2f kPa", r.ActiveKPa)
	labels["passive sigma_p"] = fmt.Sprintf("%.2f kPa", r.PassiveKPa)
	labels["water u"] = fmt.Sprintf("%.2f kPa", r.WaterKPa)
	labels["safety margin"] = fmt.Sprintf("%.2f kPa", r.MarginKpa)
	labels["recommended range"] = fmt.Sprintf("%.2f .. %.2f kPa", r.LowerKPa, r.UpperKPa)
	lines := []Line{
		{Label: "case", Value: labels["case"]},
		{Label: "Ka", Value: labels["Ka"]},
		{Label: "Kp", Value: labels["Kp"]},
		{Label: "active sigma_a", Value: labels["active sigma_a"]},
		{Label: "passive sigma_p", Value: labels["passive sigma_p"]},
		{Label: "water u", Value: labels["water u"]},
		{Label: "safety margin", Value: labels["safety margin"]},
		{Label: "recommended range", Value: labels["recommended range"]},
	}
	if r.SelfSupporting() {
		lines = append(lines, Line{
			Label: "note",
			Value: "cohesion alone holds the face; lower bound floors at zero",
		})
	}
	return lines
}

func (r Result) ReportLinesWithSoil(g soil.Geometry, p soil.SoilParams) []Line {
	out := make([]Line, 0, 8)
	for _, row := range soil.SummaryRows(g, p) {
		label, value := splitRow(row)
		out = append(out, Line{Label: label, Value: value})
	}
	return append(out, r.ReportLines()...)
}

func splitRow(row string) (string, string) {
	for i := 0; i+1 < len(row); i++ {
		if row[i] == ':' {
			return row[:i], row[i+2:]
		}
	}
	return row, ""
}
