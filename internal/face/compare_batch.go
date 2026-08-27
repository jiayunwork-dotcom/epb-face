package face

import (
	"fmt"
	"strings"
)

type CompareRow struct {
	Name       string
	LowerKPa   float64
	UpperKPa   float64
	WaterKPa   float64
	ActiveKPa  float64
	PassiveKPa float64
}

func CompareCases(cases []Params) ([]CompareRow, error) {
	out := make([]CompareRow, 0, len(cases))
	for i, p := range cases {
		res, err := Compute(p)
		if err != nil {
			return nil, fmt.Errorf("face: case %d: %w", i, err)
		}
		out = append(out, CompareRow{
			Name:       res.Name,
			LowerKPa:   res.LowerKPa,
			UpperKPa:   res.UpperKPa,
			WaterKPa:   res.WaterKPa,
			ActiveKPa:  res.ActiveKPa,
			PassiveKPa: res.PassiveKPa,
		})
	}
	return out, nil
}

func CompareText(rows []CompareRow) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== face compare ==\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "%-12s  lower=%8.2f  upper=%8.2f  u=%6.2f  Ka=%.3f  Kp=%.3f\n",
			r.Name, r.LowerKPa, r.UpperKPa, r.WaterKPa, r.ActiveKPa/r.LowerKPa, r.PassiveKPa/r.UpperKPa)
	}
	return b.String()
}

func WaterDominant(rows []CompareRow, thresholdKpa float64) []string {
	var out []string
	for _, r := range rows {
		if r.WaterKPa >= thresholdKpa {
			out = append(out, r.Name)
		}
	}
	return out
}

func SupportRatio(res Result) float64 {
	if res.LowerKPa <= 0 {
		return 0
	}
	return res.UpperKPa / res.LowerKPa
}

func BatchSupportRatio(cases []Params) ([]float64, error) {
	ratios := make([]float64, 0, len(cases))
	for i, p := range cases {
		res, err := Compute(p)
		if err != nil {
			return nil, fmt.Errorf("face: case %d: %w", i, err)
		}
		ratios = append(ratios, SupportRatio(res))
	}
	return ratios, nil
}
