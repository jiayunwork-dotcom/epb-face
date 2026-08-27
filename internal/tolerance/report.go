package tolerance

import (
	"fmt"
	"strings"

	"epb-face/internal/face"
)

func TextReport(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== epb-face sensitivity ==\n")
	fmt.Fprintf(&b, "base lower=%.2f kPa upper=%.2f kPa\n", r.BaseLower, r.BaseUpper)
	for _, p := range r.Items {
		fmt.Fprintf(&b, "  %s Δ=%+.4g  lower=%.2f (Δ=%+.2f)  upper=%.2f (Δ=%+.2f)\n",
			p.Field, p.Delta, p.LowerKPa, p.DLower, p.UpperKPa, p.DUpper)
	}
	return b.String()
}

func RunAll(p face.Params, coverRel, phiDelta float64) ([]Report, error) {
	var out []Report
	cover, err := CoverSensitivity(p, coverRel)
	if err != nil {
		return nil, err
	}
	out = append(out, cover)
	phi, err := PhiSensitivity(p, phiDelta)
	if err != nil {
		return nil, err
	}
	out = append(out, phi)
	margin := p.WithMargin(p.MarginKpa * 1.1)
	marginBase, err := face.Compute(p)
	if err != nil {
		return nil, err
	}
	marginRes, err := face.Compute(margin)
	if err != nil {
		return nil, err
	}
	out = append(out, Report{
		BaseLower: marginBase.LowerKPa,
		BaseUpper: marginBase.UpperKPa,
		Items: []Perturbation{{
			Field:    "margin_kpa",
			Delta:    0.1,
			LowerKPa: marginRes.LowerKPa,
			DLower:   marginRes.LowerKPa - marginBase.LowerKPa,
			UpperKPa: marginRes.UpperKPa,
			DUpper:   marginRes.UpperKPa - marginBase.UpperKPa,
		}},
	})
	return out, nil
}

func CohesionSensitivity(p face.Params, deltaKpa float64) (Report, error) {
	if deltaKpa <= 0 {
		return Report{}, fmt.Errorf("tolerance: deltaKpa must be positive")
	}
	base, err := face.Compute(p)
	if err != nil {
		return Report{}, err
	}
	items := make([]Perturbation, 0, 2)
	for _, sign := range []float64{-1, 1} {
		clone := p.WithCohesion(p.Soil.Cohesion + sign*deltaKpa)
		res, err := face.Compute(clone)
		if err != nil {
			return Report{}, err
		}
		items = append(items, Perturbation{
			Field:    "cohesion",
			Delta:    sign * deltaKpa,
			LowerKPa: res.LowerKPa,
			DLower:   res.LowerKPa - base.LowerKPa,
			UpperKPa: res.UpperKPa,
			DUpper:   res.UpperKPa - base.UpperKPa,
		})
	}
	return Report{BaseLower: base.LowerKPa, BaseUpper: base.UpperKPa, Items: items}, nil
}

func WaterDepthSensitivity(p face.Params, deltaM float64) (Report, error) {
	if deltaM <= 0 {
		return Report{}, fmt.Errorf("tolerance: deltaM must be positive")
	}
	if !p.Water.Present {
		return Report{}, fmt.Errorf("tolerance: water table not present")
	}
	base, err := face.Compute(p)
	if err != nil {
		return Report{}, err
	}
	items := make([]Perturbation, 0, +2)
	for _, sign := range []float64{-1, 1} {
		clone := p
		w := p.Water
		w.DepthM += sign * deltaM
		if w.DepthM < 0 {
			continue
		}
		clone.Water = w
		res, err := face.Compute(clone)
		if err != nil {
			return Report{}, err
		}
		items = append(items, Perturbation{
			Field:    "water_depth_m",
			Delta:    sign * deltaM,
			LowerKPa: res.LowerKPa,
			DLower:   res.LowerKPa - base.LowerKPa,
			UpperKPa: res.UpperKPa,
			DUpper:   res.UpperKPa - base.UpperKPa,
		})
	}
	return Report{BaseLower: base.LowerKPa, BaseUpper: base.UpperKPa, Items: items}, nil
}
