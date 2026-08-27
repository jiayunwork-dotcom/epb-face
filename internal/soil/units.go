package soil

import "math"

func BuoyantUnitWeight(gamma, gammaW float64) float64 {
	if gamma < gammaW {
		return 0
	}
	return gamma - gammaW
}

func TotalVerticalStress(gamma, z float64) float64 {
	return gamma * z
}

func EffectiveVerticalStress(gamma, z, u float64) float64 {
	return gamma*z - u
}

func ActivePressureFromEffective(ka, sigmaVEff, c float64) float64 {
	return ka*sigmaVEff - 2*c*math.Sqrt(ka)
}

func PassivePressureFromEffective(kp, sigmaVEff, c float64) float64 {
	return kp*sigmaVEff + 2*c*math.Sqrt(kp)
}

func OverburdenTons(kPa float64) float64 {
	return kPa / 9.80665
}
