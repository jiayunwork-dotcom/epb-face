package tolerance

import (
	"fmt"
	"math"

	"epb-face/internal/face"
)

type Perturbation struct {
	Field    string  `json:"field"`
	Delta    float64 `json:"delta"`
	LowerKPa float64 `json:"lower_kpa"`
	DLower   float64 `json:"d_lower"`
	UpperKPa float64 `json:"upper_kpa"`
	DUpper   float64 `json:"d_upper"`
}

type Report struct {
	BaseLower float64        `json:"base_lower_kpa"`
	BaseUpper float64        `json:"base_upper_kpa"`
	Items     []Perturbation `json:"perturbations"`
}

func CoverSensitivity(p face.Params, relDelta float64) (Report, error) {
	if relDelta <= 0 || relDelta >= 1 {
		return Report{}, fmt.Errorf("tolerance: relDelta out of range")
	}
	base, err := face.Compute(p)
	if err != nil {
		return Report{}, err
	}
	factors := []float64{1, 1 - relDelta, 1 + relDelta}
	rows, err := face.CoverSweepRows(p, factors)
	if err != nil {
		return Report{}, err
	}
	items := make([]Perturbation, 0, 2)
	if len(rows) >= 3 {
		for i, sign := range []float64{-1, 1} {
			res := rows[i+1]
			items = append(items, Perturbation{
				Field:    "cover",
				Delta:    sign * relDelta,
				LowerKPa: res.LowerKPa,
				DLower:   res.LowerKPa - base.LowerKPa,
				UpperKPa: res.UpperKPa,
				DUpper:   res.UpperKPa - base.UpperKPa,
			})
		}
	}
	return Report{BaseLower: base.LowerKPa, BaseUpper: base.UpperKPa, Items: items}, nil
}

func PhiSensitivity(p face.Params, deltaDeg float64) (Report, error) {
	if deltaDeg <= 0 {
		return Report{}, fmt.Errorf("tolerance: deltaDeg must be positive")
	}
	base, err := face.Compute(p)
	if err != nil {
		return Report{}, err
	}
	items := make([]Perturbation, 0, 2)
	for _, sign := range []float64{-1, 1} {
		clone := p.WithPhi(p.Soil.PhiDeg + sign*deltaDeg)
		res, err := face.Compute(clone)
		if err != nil {
			return Report{}, err
		}
		items = append(items, Perturbation{
			Field:    "phi_deg",
			Delta:    sign * deltaDeg,
			LowerKPa: res.LowerKPa,
			DLower:   res.LowerKPa - base.LowerKPa,
			UpperKPa: res.UpperKPa,
			DUpper:   res.UpperKPa - base.UpperKPa,
		})
	}
	return Report{BaseLower: base.LowerKPa, BaseUpper: base.UpperKPa, Items: items}, nil
}

func MaxAbsLowerDelta(r Report) float64 {
	max := 0.0
	for _, p := range r.Items {
		d := math.Abs(p.DLower)
		if d > max {
			max = d
		}
	}
	return max
}
