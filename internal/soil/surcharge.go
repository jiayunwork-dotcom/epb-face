package soil

import (
	"fmt"
	"math"
)

func TerzaghiWithSurcharge(g Geometry, p SoilParams, zM, qKPa float64) (float64, error) {
	if qKPa < 0 {
		return 0, fmt.Errorf("soil: surcharge must be non-negative")
	}
	b := SiloWidth(g)
	if b <= 0 {
		return 0, fmt.Errorf("soil: diameter must be positive")
	}
	k0, err := AtRestK0(p.PhiDeg)
	if err != nil {
		return 0, err
	}
	coeff := k0 * math.Tan(DegreesToRadians(p.PhiDeg))
	if coeff <= 0 {
		return 0, fmt.Errorf("soil: silo coefficient must be positive")
	}
	self, err := TerzaghiVertical(g, p, zM)
	if err != nil {
		return 0, err
	}
	expTerm := math.Exp(-coeff * zM / b)
	return self + qKPa*expTerm, nil
}

func SurchargeDecaysWithDepth(g Geometry, p SoilParams, qKPa float64) error {
	near, err := TerzaghiWithSurcharge(g, p, 1.0, qKPa)
	if err != nil {
		return err
	}
	far, err := TerzaghiWithSurcharge(g, p, 40.0, qKPa)
	if err != nil {
		return err
	}
	bareNear, err := TerzaghiVertical(g, p, 1.0)
	if err != nil {
		return err
	}
	bareFar, err := TerzaghiVertical(g, p, 40.0)
	if err != nil {
		return err
	}
	dNear := near - bareNear
	dFar := far - bareFar
	if dNear <= dFar {
		return fmt.Errorf("soil: surcharge increment did not decay (%g vs %g)", dNear, dFar)
	}
	return nil
}

func ZeroSurchargeMatchesBare(g Geometry, p SoilParams, zM float64) error {
	a, err := TerzaghiWithSurcharge(g, p, zM, 0)
	if err != nil {
		return err
	}
	b, err := TerzaghiVertical(g, p, zM)
	if err != nil {
		return err
	}
	if math.Abs(a-b) > 1e-9 {
		return fmt.Errorf("soil: q=0 %g != bare %g", a, b)
	}
	return nil
}
