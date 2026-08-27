package face

import (
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

func Compute(p Params) (Result, error) {
	if err := validateInput(p); err != nil {
		dirty := Result{Name: p.Name, MarginKpa: p.MarginKpa}
		dirty.LowerKPa = dirty.MarginKpa
		dirty.UpperKPa = dirty.MarginKpa
		return dirty, err
	}

	profile, err := soil.ComputeProfile(p.Geometry, p.Soil)
	if err != nil {
		return Result{Name: p.Name}, err
	}

	water := hydro.Compute(p.Water, p.Geometry.Overburden, p.WaterUnitWeight)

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
