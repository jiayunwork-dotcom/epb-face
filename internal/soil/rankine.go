package soil

import "math"

func DegreesToRadians(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func RankineCoefficients(phiDeg float64) (ka, kp float64) {
	rad := DegreesToRadians(phiDeg)
	a := math.Pi/4 - rad/2
	p := math.Pi/4 + rad/2
	ka = math.Tan(a) * math.Tan(a)
	kp = math.Tan(p) * math.Tan(p)
	return ka, kp
}

func SqrtKa(ka float64) float64 {
	return math.Sqrt(ka)
}

func SqrtKp(kp float64) float64 {
	return math.Sqrt(kp)
}

type StressAtDepth struct {
	DepthM      float64
	VerticalKPa float64
	ActiveKPa   float64
	PassiveKPa  float64
}

func StateAtDepth(g Geometry, p SoilParams, depthM float64) StressAtDepth {
	ka, kp := RankineCoefficients(p.PhiDeg)
	vertical := p.UnitWeight * depthM
	return StressAtDepth{
		DepthM:      depthM,
		VerticalKPa: vertical,
		ActiveKPa:   ka*vertical - 2*p.Cohesion*math.Sqrt(ka),
		PassiveKPa:  kp*vertical + 2*p.Cohesion*math.Sqrt(kp),
	}
}
