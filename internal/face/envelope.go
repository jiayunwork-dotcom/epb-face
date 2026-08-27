package face

import (
	"fmt"
	"math"
)

type Envelope struct {
	MinLower float64
	MaxLower float64
	MinUpper float64
	MaxUpper float64
	MinKa    float64
	MaxKa    float64
}

func ComputeEnvelope(cases []Params) (Envelope, error) {
	if len(cases) == 0 {
		return Envelope{}, fmt.Errorf("face: empty case list")
	}
	var e Envelope
	first := true
	for i, p := range cases {
		res, err := Compute(p)
		if err != nil {
			return Envelope{}, fmt.Errorf("face: case %d: %w", i, err)
		}
		if first {
			e.MinLower = res.LowerKPa
			e.MaxLower = res.LowerKPa
			e.MinUpper = res.UpperKPa
			e.MaxUpper = res.UpperKPa
			e.MinKa = res.Ka
			e.MaxKa = res.Ka
			first = false
			continue
		}
		e.MinLower = math.Min(e.MinLower, res.LowerKPa)
		e.MaxLower = math.Max(e.MaxLower, res.LowerKPa)
		e.MinUpper = math.Min(e.MinUpper, res.UpperKPa)
		e.MaxUpper = math.Max(e.MaxUpper, res.UpperKPa)
		e.MinKa = math.Min(e.MinKa, res.Ka)
		e.MaxKa = math.Max(e.MaxKa, res.Ka)
	}
	return e, nil
}

func SupportSpan(e Envelope) float64 {
	return e.MaxUpper - e.MinLower
}

func LowerSpread(cases []Params) (float64, error) {
	e, err := ComputeEnvelope(cases)
	if err != nil {
		return 0, err
	}
	return e.MaxLower - e.MinLower, nil
}

func RankByLower(cases []Params) ([]Result, error) {
	out := make([]Result, 0, len(cases))
	for i, p := range cases {
		res, err := Compute(p)
		if err != nil {
			return nil, fmt.Errorf("face: case %d: %w", i, err)
		}
		out = append(out, res)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].LowerKPa < out[i].LowerKPa {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}

func MarginHeadroom(p Params) (float64, error) {
	res, err := Compute(p)
	if err != nil {
		return 0, err
	}
	return res.UpperKPa - res.LowerKPa, nil
}
