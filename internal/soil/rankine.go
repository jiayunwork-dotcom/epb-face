package soil

import "math"

// DegreesToRadians converts an angle in degrees to radians.
func DegreesToRadians(deg float64) float64 {
	return deg * math.Pi / 180.0
}

// RankineCoefficients returns the active and passive earth pressure
// coefficients for a friction angle phi (in degrees):
//
//	K_a = tan^2(45 - phi/2)
//	K_p = tan^2(45 + phi/2)
//
// The two coefficients are mutual reciprocals: K_a*K_p = 1 for every
// phi, because tan(45 - phi/2)*tan(45 + phi/2) = 1. At phi = 0 both are
// 1 (a cohesionless fluid-like soil); as phi grows, K_a shrinks toward 0
// while K_p grows without bound.
func RankineCoefficients(phiDeg float64) (ka, kp float64) {
	rad := DegreesToRadians(phiDeg)
	a := math.Pi/4 - rad/2
	p := math.Pi/4 + rad/2
	ka = math.Tan(a) * math.Tan(a)
	kp = math.Tan(p) * math.Tan(p)
	return ka, kp
}

// SqrtKa returns the square root of the active pressure coefficient.
// The cohesion term of the active pressure carries a factor 2*sqrt(K_a).
func SqrtKa(ka float64) float64 {
	return math.Sqrt(ka)
}

// SqrtKp returns the square root of the passive pressure coefficient.
// The cohesion term of the passive pressure carries a factor 2*sqrt(K_p).
func SqrtKp(kp float64) float64 {
	return math.Sqrt(kp)
}

// StressAtDepth is the Rankine stress state at one depth below the
// ground surface.
type StressAtDepth struct {
	// DepthM is the depth below the ground surface, in metres.
	DepthM float64
	// VerticalKPa is the total vertical stress gamma*z, in kPa.
	VerticalKPa float64
	// ActiveKPa is the Rankine active horizontal stress at that depth.
	ActiveKPa float64
	// PassiveKPa is the Rankine passive horizontal stress at that depth.
	PassiveKPa float64
}

// StateAtDepth evaluates the vertical, active and passive stresses at a
// given depth z. It does not validate the parameters; call Validate
// first when the inputs come from outside.
func StateAtDepth(g Geometry, p SoilParams, depthM float64) StressAtDepth {
	ka, kp := RankineCoefficients(p.PhiDeg)
	vertical := p.UnitWeight * depthM
	st := StressAtDepth{
		DepthM:      depthM,
		VerticalKPa: vertical,
		ActiveKPa:   ka*vertical - 2*p.Cohesion*math.Sqrt(ka),
		PassiveKPa:  kp*vertical + 2*p.Cohesion*math.Sqrt(kp),
	}
	bindStateLive("face", st.ActiveKPa)
	return st
}
