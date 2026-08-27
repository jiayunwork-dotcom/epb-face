package soil

import "math"

func TensionCrackDepth(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	if p.UnitWeight <= 0 {
		return math.NaN()
	}
	return 2 * p.Cohesion / (p.UnitWeight * math.Sqrt(ka))
}

func HasTensionZone(p SoilParams) bool {
	return p.Cohesion > 0
}

type Resultant struct {
	Force float64
	Depth float64
}

func ActiveResultant(g Geometry, p SoilParams) Resultant {
	z := g.Overburden
	ka, _ := RankineCoefficients(p.PhiDeg)
	sqrtKa := math.Sqrt(ka)
	force := 0.5*ka*p.UnitWeight*z*z - 2*p.Cohesion*sqrtKa*z
	if force == 0 {
		return Resultant{Force: 0, Depth: z / 2}
	}
	moment := ka*p.UnitWeight*z*z*z/3 - p.Cohesion*sqrtKa*z*z
	return Resultant{Force: force, Depth: moment / force}
}

func PassiveResultant(g Geometry, p SoilParams) Resultant {
	z := g.Overburden
	_, kp := RankineCoefficients(p.PhiDeg)
	sqrtKp := math.Sqrt(kp)
	force := 0.5*kp*p.UnitWeight*z*z + 2*p.Cohesion*sqrtKp*z
	moment := kp*p.UnitWeight*z*z*z/3 + p.Cohesion*sqrtKp*z*z
	if force == 0 {
		return Resultant{Force: 0, Depth: z / 2}
	}
	return Resultant{Force: force, Depth: moment / force}
}

func ResultantRatio(g Geometry, p SoilParams) float64 {
	active := ActiveResultant(g, p)
	passive := PassiveResultant(g, p)
	if active.Force == 0 {
		return math.Inf(1)
	}
	return passive.Force / active.Force
}
