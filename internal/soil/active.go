package soil

import "math"

func ActivePressure(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	return ka*p.UnitWeight*g.Overburden - 2*p.Cohesion*math.Sqrt(ka)
}

func ActivePressureAtCohesionless(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	return ka * p.UnitWeight * g.Overburden
}

func CohesionTerm(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	return 2 * p.Cohesion * math.Sqrt(ka)
}
