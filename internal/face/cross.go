package face

import (
	"fmt"
	"math"

	"epb-face/internal/hydro"
)

// Cross-rule names reported by the cross subcommand.
const (
	// RuleCoverDoubling covers the "thicker cover raises support"
	// invariant.
	RuleCoverDoubling = "cover doubling"
	// RuleFrictionStep covers the "higher friction lowers the active
	// pressure" invariant.
	RuleFrictionStep = "friction step"
	// RuleWaterStep covers the "water above the face adds gamma_w*h_w"
	// invariant.
	RuleWaterStep = "water table step"
	// RuleDryNoWater covers the "a dry case always reports u = 0"
	// invariant.
	RuleDryNoWater = "dry case u = 0"
	// RuleLowerBoundFloor covers the "self-supporting soil floors the
	// lower bound at u + margin" invariant.
	RuleLowerBoundFloor = "lower bound floor"
)

// DoublingFactor is the cover multiplier used by the cover-doubling
// rule.
const DoublingFactor = 2.0

// FrictionStepDegrees is the friction increase used by the friction
// rule: 20 degrees raised to 35 degrees.
const FrictionStepDegrees = 15.0

// WaterHeadMetres is the head added when the water table is moved above
// the face by the water-step rule.
const WaterHeadMetres = 3.0

// Report is the outcome of one cross-rule check.
type Report struct {
	// Rule identifies the invariant that was checked.
	Rule string
	// Pass reports whether the invariant held.
	Pass bool
	// Message describes what was computed, with numbers.
	Message string
}

// CheckCoverDoubling doubles only the overburden and verifies the model
// response:
//
//   - the active pressure must rise (it is strictly increasing in z);
//   - for a cohesionless soil the active pressure must double exactly;
//   - the recommended lower bound must rise whenever the active
//     pressure is positive.
//
// The message reports the measured ratio so the user can see the
// response at a glance.
func CheckCoverDoubling(base Params) (Report, error) {
	baseRes, err := Compute(base)
	if err != nil {
		return Report{}, err
	}
	doubled := base.WithCover(DoublingFactor)
	dRes, err := Compute(doubled)
	if err != nil {
		return Report{}, err
	}

	ratio := dRes.ActiveKPa / baseRes.ActiveKPa
	pass := dRes.ActiveKPa > baseRes.ActiveKPa
	if baseRes.ActiveKPa > 0 {
		pass = pass && dRes.LowerKPa > baseRes.LowerKPa
	}
	if base.Soil.Cohesionless() {
		pass = pass && math.Abs(ratio-DoublingFactor) < 1e-9
	}

	var msg string
	if base.Soil.Cohesionless() {
		msg = fmt.Sprintf("sigma_a %.2f -> %.2f kPa (ratio %.4f, exact %g expected)",
			baseRes.ActiveKPa, dRes.ActiveKPa, ratio, DoublingFactor)
	} else {
		msg = fmt.Sprintf("sigma_a %.2f -> %.2f kPa (ratio %.4f), lower bound %.2f -> %.2f kPa",
			baseRes.ActiveKPa, dRes.ActiveKPa, ratio, baseRes.LowerKPa, dRes.LowerKPa)
	}
	return Report{Rule: RuleCoverDoubling, Pass: pass, Message: msg}, nil
}

// CheckFrictionStep raises only the friction angle by
// FrictionStepDegrees and verifies that both K_a and sigma_a fall.
func CheckFrictionStep(base Params) (Report, error) {
	lowRes, err := Compute(base)
	if err != nil {
		return Report{}, err
	}
	raised := base.WithPhi(base.Soil.PhiDeg + FrictionStepDegrees)
	highRes, err := Compute(raised)
	if err != nil {
		return Report{}, err
	}

	pass := highRes.Ka < lowRes.Ka && highRes.ActiveKPa < lowRes.ActiveKPa
	msg := fmt.Sprintf("Ka %.4f -> %.4f, sigma_a %.2f -> %.2f kPa",
		lowRes.Ka, highRes.Ka, lowRes.ActiveKPa, highRes.ActiveKPa)
	return Report{Rule: RuleFrictionStep, Pass: pass, Message: msg}, nil
}

// CheckWaterStep rebuilds the case with the water table below the face
// and then with the table lifted WaterHeadMetres above the face, keeping
// every other input fixed. The total support must rise by exactly
// u = gamma_w * h_w on both bounds.
func CheckWaterStep(base Params) (Report, error) {
	faceDepth := base.Geometry.Overburden
	underTable := hydro.TableBelowFace(faceDepth + 1)
	overTable := hydro.TableAboveFace(faceDepth, WaterHeadMetres)

	under, err := Compute(base.WithWaterTable(underTable))
	if err != nil {
		return Report{}, err
	}
	over, err := Compute(base.WithWaterTable(overTable))
	if err != nil {
		return Report{}, err
	}

	u := hydro.Compute(overTable, faceDepth, base.WaterUnitWeight).KPa
	lowerDelta := over.LowerKPa - under.LowerKPa
	upperDelta := over.UpperKPa - under.UpperKPa
	pass := math.Abs(lowerDelta-u) < 1e-9 && math.Abs(upperDelta-u) < 1e-9 && over.WaterKPa > 0
	msg := fmt.Sprintf("u 0.00 -> %.2f kPa, bounds +%.2f kPa",
		u, lowerDelta)
	return Report{Rule: RuleWaterStep, Pass: pass, Message: msg}, nil
}

// CheckDryNoWater verifies that a dry case reports a zero water pressure
// end to end: the hydro package computes 0 and the face package carries
// it into both bounds without inventing a pressure.
func CheckDryNoWater(base Params) (Report, error) {
	dry := base.WithWaterTable(hydro.Dry())
	res, err := Compute(dry)
	if err != nil {
		return Report{}, err
	}
	pass := res.WaterKPa == 0 && res.LowerKPa <= res.PassiveKPa
	msg := fmt.Sprintf("u = %.2f kPa with a dry table", res.WaterKPa)
	return Report{Rule: RuleDryNoWater, Pass: pass, Message: msg}, nil
}

// CheckLowerBoundFloor verifies that a self-supporting soil (negative
// active pressure) floors the recommended lower bound at u + margin
// instead of reporting a negative support pressure. The cohesion is
// boosted until the active pressure is guaranteed negative.
func CheckLowerBoundFloor(base Params) (Report, error) {
	stiff := base.WithCohesion(10 * base.Soil.UnitWeight * base.Geometry.Overburden)
	res, err := Compute(stiff)
	if err != nil {
		return Report{}, err
	}
	want := res.WaterKPa + res.MarginKpa
	pass := res.SelfSupporting() && math.Abs(res.LowerKPa-want) < 1e-9
	msg := fmt.Sprintf("sigma_a %.2f kPa, lower bound floored at %.2f kPa",
		res.ActiveKPa, res.LowerKPa)
	return Report{Rule: RuleLowerBoundFloor, Pass: pass, Message: msg}, nil
}

// RunAll evaluates every cross rule for a case and returns the reports
// in a stable order: cover doubling, friction step, water table step,
// dry-case pressure and lower-bound floor.
func RunAll(base Params) ([]Report, error) {
	cover, err := CheckCoverDoubling(base)
	if err != nil {
		return nil, err
	}
	friction, err := CheckFrictionStep(base)
	if err != nil {
		return nil, err
	}
	water, err := CheckWaterStep(base)
	if err != nil {
		return nil, err
	}
	dry, err := CheckDryNoWater(base)
	if err != nil {
		return nil, err
	}
	floor, err := CheckLowerBoundFloor(base)
	if err != nil {
		return nil, err
	}
	return []Report{cover, friction, water, dry, floor}, nil
}
