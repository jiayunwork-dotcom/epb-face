package soil

import (
	"fmt"
	"math"
)

func AtRestK0(phiDeg float64) (float64, error) {
	if phiDeg <= 0 || phiDeg >= 90 {
		return 0, fmt.Errorf("soil: phi must be in (0, 90)")
	}
	k0 := 1 - math.Sin(DegreesToRadians(phiDeg))
	if k0 <= 0 || k0 >= 1 {
		return 0, fmt.Errorf("soil: K0 out of range")
	}
	return k0, nil
}

func K0BetweenRankine(phiDeg float64) error {
	ka, kp := RankineCoefficients(phiDeg)
	k0, err := AtRestK0(phiDeg)
	if err != nil {
		return err
	}
	if k0 < ka-1e-12 || k0 > kp+1e-12 {
		return fmt.Errorf("soil: K0=%.6g not between Ka=%.6g and Kp=%.6g", k0, ka, kp)
	}
	return nil
}

func SiloWidth(g Geometry) float64 {
	if g.Diameter <= 0 {
		return 0
	}
	return g.Diameter
}

func TerzaghiVertical(g Geometry, p SoilParams, zM float64) (float64, error) {
	if zM < 0 {
		return 0, fmt.Errorf("soil: depth must be non-negative")
	}
	b := SiloWidth(g)
	if b <= 0 {
		return 0, fmt.Errorf("soil: diameter must be positive")
	}
	k0, err := AtRestK0(p.PhiDeg)
	if err != nil {
		return 0, err
	}
	rad := DegreesToRadians(p.PhiDeg)
	tanD := math.Tan(rad)
	if tanD <= 0 {
		return 0, fmt.Errorf("soil: tan(phi) must be positive")
	}
	coeff := k0 * tanD
	gamma := p.UnitWeight
	limit := gamma * b / coeff
	expTerm := math.Exp(-coeff * zM / b)
	sigma := limit * (1 - expTerm)
	if p.Cohesion > 0 {
		sigma -= 2 * p.Cohesion * math.Sqrt(k0) * (1 - expTerm)
		if sigma < 0 {
			sigma = 0
		}
	}
	return sigma, nil
}

func ArchingRatio(g Geometry, p SoilParams, zM float64) (float64, error) {
	over := p.UnitWeight * zM
	if over <= 0 {
		return 0, fmt.Errorf("soil: overburden must be positive")
	}
	arch, err := TerzaghiVertical(g, p, zM)
	if err != nil {
		return 0, err
	}
	return arch / over, nil
}

func DeepSiloAsymptote(g Geometry, p SoilParams) (float64, error) {
	return TerzaghiVertical(g, p, 1e6)
}
