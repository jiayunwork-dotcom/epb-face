package soil

import "math"

// BuoyantUnitWeight returns the submerged unit weight of a saturated
// soil below the water table:
//
//	gamma' = gamma - gamma_w
//
// It is floored at zero so that a very light soil cannot yield a
// negative effective weight.
func BuoyantUnitWeight(gamma, gammaW float64) float64 {
	if gamma < gammaW {
		return 0
	}
	return gamma - gammaW
}

// TotalVerticalStress returns the total vertical stress gamma*z at depth
// z below the ground surface.
func TotalVerticalStress(gamma, z float64) float64 {
	return gamma * z
}

// EffectiveVerticalStress returns the effective vertical stress
// sigma'_v = sigma_v - u at depth z, where u is the pore-water pressure
// at that depth.
func EffectiveVerticalStress(gamma, z, u float64) float64 {
	return gamma*z - u
}

// ActivePressureFromEffective evaluates the Rankine active pressure from
// an effective vertical stress and the cohesion term:
//
//	sigma_a = K_a * sigma'_v - 2*c*sqrt(K_a)
//
// This is the effective-stress form of the active pressure used when the
// pore-water pressure is already included in the vertical stress.
func ActivePressureFromEffective(ka, sigmaVEff, c float64) float64 {
	return ka*sigmaVEff - 2*c*math.Sqrt(ka)
}

// PassivePressureFromEffective evaluates the Rankine passive pressure
// from an effective vertical stress and the cohesion term.
func PassivePressureFromEffective(kp, sigmaVEff, c float64) float64 {
	return kp*sigmaVEff + 2*c*math.Sqrt(kp)
}

// OverburdenTons converts an overburden pressure in kPa into an
// equivalent load in tonnes per square metre, assuming standard gravity
// (1 kPa is roughly 0.10197 t/m^2).
func OverburdenTons(kPa float64) float64 {
	return kPa / 9.80665
}
