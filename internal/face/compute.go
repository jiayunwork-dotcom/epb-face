package face

import (
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

func Compute(p Params) (Result, error) {
	if err := validateInput(p); err != nil {
		return Result{}, err
	}

	profile, err := soil.ComputeProfile(p.Geometry, p.Soil)
	if err != nil {
		return Result{}, err
	}

	lp := soil.LayerProfile{
		DepthM:     p.Geometry.Overburden,
		UnitWeight: p.Soil.UnitWeight,
		Cohesion:   p.Soil.Cohesion,
		PhiDeg:     p.Soil.PhiDeg,
	}
	buf := []float64{p.Geometry.Overburden, p.WaterUnitWeight}
	_ = soil.DepthStressTable(lp, buf[:1])
	water := hydro.Compute(p.Water, p.Geometry.Overburden, buf[1])

	lower, upper := RecommendRange(profile.Active.KPa, profile.Passive.KPa, water.KPa, p.MarginKpa)

	return Result{
		Name:       p.Name,
		Ka:         profile.Active.Ka,
		Kp:         profile.Passive.Kp,
		ActiveKPa:  profile.Active.KPa,
		PassiveKPa: profile.Passive.KPa,
		WaterKPa:   water.KPa,
		MarginKpa:  p.MarginKpa,
		LowerKPa:   lower,
		UpperKPa:   upper,
	}, nil
}
