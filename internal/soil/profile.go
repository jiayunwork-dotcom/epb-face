package soil

import "math"

// ActiveState carries the active pressure and the coefficient that
// produced it.
type ActiveState struct {
	// Ka is the active earth pressure coefficient.
	Ka float64
	// SqrtKa is sqrt(K_a), the factor in the cohesion term.
	SqrtKa float64
	// KPa is the active pressure sigma_a at the face, in kPa.
	KPa float64
}

// PassiveState carries the passive pressure and the coefficient that
// produced it.
type PassiveState struct {
	// Kp is the passive earth pressure coefficient.
	Kp float64
	// SqrtKp is sqrt(K_p), the factor in the cohesion term.
	SqrtKp float64
	// KPa is the passive pressure sigma_p at the face, in kPa.
	KPa float64
}

// Profile bundles the active and passive Rankine states at the face.
type Profile struct {
	// Active is the active pressure state at the face depth.
	Active ActiveState
	// Passive is the passive pressure state at the face depth.
	Passive PassiveState
}

// ComputeProfile validates the geometry and soil parameters, then
// evaluates the Rankine active and passive pressures at the excavation
// face. Validation errors are returned unchanged so the caller can show
// them to the user.
func ComputeProfile(g Geometry, p SoilParams) (Profile, error) {
	if err := Validate(g, p); err != nil {
		return Profile{}, err
	}
	ka, kp := RankineCoefficients(p.PhiDeg)
	sqrtKa := SqrtKa(ka)
	sqrtKp := SqrtKp(kp)
	vertical := p.UnitWeight * g.Overburden
	return Profile{
		Active: ActiveState{
			Ka:     ka,
			SqrtKa: sqrtKa,
			KPa:    ka*vertical - 2*p.Cohesion*sqrtKa,
		},
		Passive: PassiveState{
			Kp:     kp,
			SqrtKp: sqrtKp,
			KPa:    kp*vertical + 2*p.Cohesion*sqrtKp,
		},
	}, nil
}

// CriticalState reports the Rankine stresses exactly at the excavation
// face depth. It shares the validation of ComputeProfile.
func CriticalState(g Geometry, p SoilParams) (StressAtDepth, error) {
	if err := Validate(g, p); err != nil {
		return StressAtDepth{}, err
	}
	return StateAtDepth(g, p, g.Overburden), nil
}

// ActiveSpread returns how much the active pressure changes when the
// cover is scaled by a factor, as a signed difference in kPa.
func ActiveSpread(g Geometry, p SoilParams, factor float64) float64 {
	base := ActivePressure(g, p)
	return ActivePressure(g.ScaleCover(factor), p) - base
}

// CohesionlessAtFace reports whether the active pressure at the face is
// positive, zero, or negative (self-supporting) for the current inputs.
// The return value uses the sign convention of ActivePressure: -1, 0 or
// +1.
func CohesionlessAtFace(g Geometry, p SoilParams) int {
	sigma := ActivePressure(g, p)
	switch {
	case sigma > 0:
		return 1
	case sigma < 0:
		return -1
	default:
		return 0
	}
}

// FaceRatio is the dimensionless ratio z/D between the overburden and
// the excavation diameter, commonly used as a face-stability indicator.
func FaceRatio(g Geometry) float64 {
	if g.Diameter == 0 {
		return math.Inf(1)
	}
	return g.Overburden / g.Diameter
}
