package face

import (
	"fmt"
	"math"
)

func VolumeLossRatio(activeKPa, faceKPa, kRelax float64) (float64, error) {
	if activeKPa <= 0 {
		return 0, fmt.Errorf("face: active pressure must be positive")
	}
	if kRelax <= 0 {
		return 0, fmt.Errorf("face: relaxation coefficient must be positive")
	}
	excess := (faceKPa - activeKPa) / activeKPa
	vl := math.Exp(-kRelax * excess)
	if vl < 0 {
		vl = 0
	}
	if vl > 1 {
		vl = 1
	}
	return vl, nil
}

func VolumeLossAtActiveEqualsOne(kRelax float64) error {
	vl, err := VolumeLossRatio(100, 100, kRelax)
	if err != nil {
		return err
	}
	if math.Abs(vl-1) > 1e-12 {
		return fmt.Errorf("face: VL at active balance = %g, want 1", vl)
	}
	return nil
}

func VolumeLossDecreasesWithSupport(activeKPa, pLow, pHigh, kRelax float64) error {
	lo, err := VolumeLossRatio(activeKPa, pLow, kRelax)
	if err != nil {
		return err
	}
	hi, err := VolumeLossRatio(activeKPa, pHigh, kRelax)
	if err != nil {
		return err
	}
	if pHigh <= pLow {
		return fmt.Errorf("face: pHigh must exceed pLow")
	}
	if hi >= lo-1e-12 && pHigh > pLow {
		if hi > lo+1e-12 {
			return fmt.Errorf("face: higher support increased volume loss %g → %g", lo, hi)
		}
	}
	if hi > lo+1e-9 {
		return fmt.Errorf("face: volume loss not decreasing")
	}
	return nil
}

func SeepageEffectiveSupport(faceKPa, waterKPa float64) float64 {
	eff := faceKPa - waterKPa
	if eff < 0 {
		return 0
	}
	return eff
}

func DryVersusSeepage(p Params) (dry, wet float64, err error) {
	res, err := Compute(p)
	if err != nil {
		return 0, 0, err
	}
	dry = res.LowerKPa - res.WaterKPa
	wet = SeepageEffectiveSupport(res.LowerKPa, res.WaterKPa)
	return dry, wet, nil
}
