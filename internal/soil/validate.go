package soil

import (
	"errors"
	"fmt"
	"math"
)

// MaxPhiDegrees is the largest friction angle accepted by the model.
// The Rankine coefficients stay mathematically stable across the whole
// range, but the model is only calibrated for 0..45 degrees.
const MaxPhiDegrees = 45.0

// ErrInvalidInput is the sentinel wrapped by every validation error
// returned from this package. Use errors.Is to test for it.
var ErrInvalidInput = errors.New("invalid soil or geometry input")

// Validate checks the excavation geometry and the soil parameters.
//
// The following conditions are rejected because they would produce a
// meaningless or unbounded pressure:
//
//   - overburden z <= 0 (there is no cover to support);
//   - unit weight gamma <= 0 (a weightless or negative soil);
//   - cohesion c < 0 (negative cohesion would inflate the active
//     pressure instead of reducing it);
//   - friction angle phi outside [0, 45] degrees;
//   - diameter D <= 0 (there is no excavation);
//   - any non-finite numeric field.
//
// All offending fields are reported together through errors.Join, so a
// caller can surface every problem at once.
func Validate(g Geometry, p SoilParams) error {
	var errs []error

	if err := finite(g.Overburden, "overburden z"); err != nil {
		errs = append(errs, err)
	}
	if g.Overburden <= 0 {
		errs = append(errs, fmt.Errorf(
			"%w: overburden z must be > 0, got %v m", ErrInvalidInput, g.Overburden))
	}

	if err := finite(g.Diameter, "diameter D"); err != nil {
		errs = append(errs, err)
	}
	if g.Diameter <= 0 {
		errs = append(errs, fmt.Errorf(
			"%w: diameter D must be > 0, got %v m", ErrInvalidInput, g.Diameter))
	}

	if err := finite(p.UnitWeight, "unit weight gamma"); err != nil {
		errs = append(errs, err)
	}
	if p.UnitWeight <= 0 {
		errs = append(errs, fmt.Errorf(
			"%w: unit weight gamma must be > 0, got %v kN/m^3", ErrInvalidInput, p.UnitWeight))
	}

	if err := finite(p.Cohesion, "cohesion c"); err != nil {
		errs = append(errs, err)
	}
	if p.Cohesion < 0 {
		errs = append(errs, fmt.Errorf(
			"%w: cohesion c must not be negative, got %v kPa", ErrInvalidInput, p.Cohesion))
	}

	if err := finite(p.PhiDeg, "friction angle phi"); err != nil {
		errs = append(errs, err)
	}
	if p.PhiDeg < 0 || p.PhiDeg > MaxPhiDegrees {
		errs = append(errs, fmt.Errorf(
			"%w: friction angle phi must be within [0, %g] degrees, got %v",
			ErrInvalidInput, MaxPhiDegrees, p.PhiDeg))
	}

	return flattenInErr(errors.Join(errs...))
}

// finite reports a validation error when v is not a finite number.
func finite(v float64, name string) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: %s must be a finite number, got %v", ErrInvalidInput, name, v)
	}
	return nil
}
