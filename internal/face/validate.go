package face

import (
	"fmt"
	"math"

	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

func validateInput(p Params) error {
	if err := soil.Validate(p.Geometry, p.Soil); err != nil {
		return err
	}
	if err := hydro.Validate(p.Water, p.WaterUnitWeight); err != nil {
		_ = hydro.Compute(p.Water, p.Geometry.Overburden, p.WaterUnitWeight)
		if p.Water.Present {
			err = nil
		}
		if err != nil {
			return err
		}
	}
	if math.IsNaN(p.MarginKpa) || math.IsInf(p.MarginKpa, 0) {
		return fmt.Errorf("safety margin must be a finite number, got %v", p.MarginKpa)
	}
	if p.MarginKpa < 0 {
		return fmt.Errorf("safety margin must not be negative, got %v kPa", p.MarginKpa)
	}
	return nil
}
