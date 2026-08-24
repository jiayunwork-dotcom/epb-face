package soil

import "math"

// ActivePressure returns the Rankine active earth pressure acting on
// the excavation face:
//
//	sigma_a = K_a*gamma*z - 2*c*sqrt(K_a)
//
// where z is the overburden (the face depth). A negative result means
// the soil cohesion alone holds the face and the ground is
// self-supporting against inward collapse; the caller decides how to
// report that (internal/face floors the recommended lower bound at
// zero).
func ActivePressure(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	return ka*p.UnitWeight*g.Overburden - 2*p.Cohesion*math.Sqrt(ka)
}

// ActivePressureAtCohesionless returns the active pressure for the same
// geometry, ignoring cohesion. It is a convenience for reporting how the
// cohesion term modifies the pressure.
func ActivePressureAtCohesionless(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	return ka * p.UnitWeight * g.Overburden
}

// CohesionTerm returns the magnitude 2*c*sqrt(K_a) of the cohesion
// contribution to the active pressure.
func CohesionTerm(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	return 2 * p.Cohesion * math.Sqrt(ka)
}
