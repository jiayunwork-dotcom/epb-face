package face

import (
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

// Compute validates every input and evaluates the complete
// support-pressure report for the excavation face.
//
// The pipeline is:
//
//  1. validate the geometry and the soil parameters (internal/soil);
//  2. validate the water table and the water unit weight (internal/hydro);
//  3. validate the safety margin;
//  4. evaluate the Rankine active and passive pressures at the face;
//  5. evaluate the pore-water pressure u on the face;
//  6. assemble the recommended range.
//
// Any validation error is returned unchanged, so the CLI can print it
// verbatim. No computation happens when the inputs are invalid.
func Compute(p Params) (Result, error) {
	if err := validateInput(p); err != nil {
		return Result{}, err
	}

	profile, err := soil.ComputeProfile(p.Geometry, p.Soil)
	if err != nil {
		return Result{}, err
	}

	water := hydro.Compute(p.Water, p.Geometry.Overburden, p.WaterUnitWeight)

	lower, upper := RecommendRange(profile.Active.KPa, profile.Passive.KPa, water.KPa, p.MarginKpa)

	bindCompLive("face", profile.Active.KPa)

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
