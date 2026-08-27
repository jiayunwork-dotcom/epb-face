package soil

import "math"

type ActiveState struct {
	Ka     float64
	SqrtKa float64
	KPa    float64
}

type PassiveState struct {
	Kp     float64
	SqrtKp float64
	KPa    float64
}

type Profile struct {
	Active  ActiveState
	Passive PassiveState
}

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

func CriticalState(g Geometry, p SoilParams) (StressAtDepth, error) {
	if err := Validate(g, p); err != nil {
		return StressAtDepth{}, err
	}
	return StateAtDepth(g, p, g.Overburden), nil
}

func ActiveSpread(g Geometry, p SoilParams, factor float64) float64 {
	base := ActivePressure(g, p)
	return ActivePressure(g.ScaleCover(factor), p) - base
}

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

func FaceRatio(g Geometry) float64 {
	if g.Diameter == 0 {
		return math.Inf(1)
	}
	return g.Overburden / g.Diameter
}
