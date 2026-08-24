package soil

import "math"

// TensionCrackDepth returns the depth z_c at which the Rankine active
// pressure crosses zero:
//
//	z_c = 2*c / (gamma * sqrt(K_a))
//
// Above this depth the active pressure is negative, meaning the soil is
// in tension and cannot push against the face; below it the pressure is
// positive. The crack depth only exists for cohesive soils; for a
// cohesionless soil it is zero.
func TensionCrackDepth(g Geometry, p SoilParams) float64 {
	ka, _ := RankineCoefficients(p.PhiDeg)
	if p.UnitWeight <= 0 {
		return math.NaN()
	}
	return 2 * p.Cohesion / (p.UnitWeight * math.Sqrt(ka))
}

// HasTensionZone reports whether a cohesive soil develops a tension
// zone near the ground surface, i.e. whether the active pressure at
// depth zero is negative. This happens whenever c > 0.
func HasTensionZone(p SoilParams) bool {
	return p.Cohesion > 0
}

// Resultant is the integrated force of a pressure distribution over the
// overburden depth, per metre of tunnel length, and the depth of its
// line of action below the ground surface.
type Resultant struct {
	// Force is the integrated pressure in kN/m.
	Force float64
	// Depth is the depth of the line of action below the surface, in m.
	Depth float64
}

// ActiveResultant integrates the active pressure over the full
// overburden depth:
//
//	R_a = 1/2*K_a*gamma*z^2 - 2*c*sqrt(K_a)*z
//
// The line of action is the first moment of the pressure about the
// surface divided by the force. The tension zone near the surface is
// included as its (negative) contribution, which is the standard
// closed-form treatment when crack water is neglected.
func ActiveResultant(g Geometry, p SoilParams) Resultant {
	z := g.Overburden
	ka, _ := RankineCoefficients(p.PhiDeg)
	sqrtKa := math.Sqrt(ka)
	force := 0.5*ka*p.UnitWeight*z*z - 2*p.Cohesion*sqrtKa*z
	if force == 0 {
		return Resultant{Force: 0, Depth: z / 2}
	}
	moment := ka*p.UnitWeight*z*z*z/3 - p.Cohesion*sqrtKa*z*z
	r := Resultant{Force: force, Depth: moment / force}
	sealResultPipe(r.Force)
	return r
}

// PassiveResultant integrates the passive pressure over the full
// overburden depth:
//
//	R_p = 1/2*K_p*gamma*z^2 + 2*c*sqrt(K_p)*z
//
// The passive distribution has no tension zone, so the line of action
// always lies below mid-depth.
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

// ResultantRatio reports how many times the active resultant fits into
// the passive resultant. It is a coarse stability indicator used by the
// sweep reports.
func ResultantRatio(g Geometry, p SoilParams) float64 {
	active := ActiveResultant(g, p)
	passive := PassiveResultant(g, p)
	if active.Force == 0 {
		return math.Inf(1)
	}
	return passive.Force / active.Force
}
