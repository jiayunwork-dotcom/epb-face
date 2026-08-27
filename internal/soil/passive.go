package soil

import "math"

func PassivePressure(g Geometry, p SoilParams) float64 {
	_, kp := RankineCoefficients(p.PhiDeg)
	return kp*p.UnitWeight*g.Overburden + 2*p.Cohesion*math.Sqrt(kp)
}

func PassivePressureAtCohesionless(g Geometry, p SoilParams) float64 {
	_, kp := RankineCoefficients(p.PhiDeg)
	return kp * p.UnitWeight * g.Overburden
}

func PassiveCohesionTerm(g Geometry, p SoilParams) float64 {
	_, kp := RankineCoefficients(p.PhiDeg)
	return 2 * p.Cohesion * math.Sqrt(kp)
}
