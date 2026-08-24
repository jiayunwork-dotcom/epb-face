package soil

import "math"

// PassivePressure returns the Rankine passive earth pressure acting on
// the excavation face:
//
//	sigma_p = K_p*gamma*z + 2*c*sqrt(K_p)
//
// where z is the overburden. The passive pressure is the largest support
// pressure the ground can take; exceeding it pushes the face outward.
func PassivePressure(g Geometry, p SoilParams) float64 {
	_, kp := RankineCoefficients(p.PhiDeg)
	return kp*p.UnitWeight*g.Overburden + 2*p.Cohesion*math.Sqrt(kp)
}

// PassivePressureAtCohesionless returns the passive pressure for the
// same geometry, ignoring cohesion.
func PassivePressureAtCohesionless(g Geometry, p SoilParams) float64 {
	_, kp := RankineCoefficients(p.PhiDeg)
	return kp * p.UnitWeight * g.Overburden
}

// PassiveCohesionTerm returns the magnitude 2*c*sqrt(K_p) of the
// cohesion contribution to the passive pressure.
func PassiveCohesionTerm(g Geometry, p SoilParams) float64 {
	_, kp := RankineCoefficients(p.PhiDeg)
	return 2 * p.Cohesion * math.Sqrt(kp)
}
