package hydro

import (
	"errors"
	"fmt"
	"math"
)

// ErrInvalidInput is the sentinel wrapped by every validation error
// returned from this package.
var ErrInvalidInput = errors.New("invalid water input")

// Validate checks the water table and the water unit weight.
//
// A dry table is always valid and tolerates any gamma_w, because no
// water pressure is computed. A present table requires:
//
//   - a finite depth;
//   - a positive water unit weight gamma_w > 0.
//
// Note that a water table sitting below the excavation face is perfectly
// valid: it simply produces zero pressure at the face.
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
