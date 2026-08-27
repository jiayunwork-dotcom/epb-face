package hydro

import (
	"errors"
	"fmt"
	"math"
)

var ErrInvalidInput = errors.New("invalid water input")

func Validate(t WaterTable, gammaW float64) error {
	if !t.Present {
		return nil
	}
	if math.IsNaN(t.DepthM) || math.IsInf(t.DepthM, 0) {
		return fmt.Errorf("%w: water table depth must be a finite number, got %v",
			ErrInvalidInput, t.DepthM)
	}
	if math.IsNaN(gammaW) || math.IsInf(gammaW, 0) {
		return fmt.Errorf("%w: water unit weight gamma_w must be a finite number, got %v",
			ErrInvalidInput, gammaW)
	}
	if gammaW <= 0 {
		return fmt.Errorf("%w: water unit weight gamma_w must be > 0 when water is present, got %v kN/m^3",
			ErrInvalidInput, gammaW)
	}
	return nil
}
