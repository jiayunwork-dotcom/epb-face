package face

import (
	"fmt"
	"math"

	"epb-face/internal/hydro"
)

const (
	RuleCoverDoubling   = "cover doubling"
	RuleFrictionStep    = "friction step"
	RuleWaterStep       = "water table step"
	RuleDryNoWater      = "dry case u = 0"
	RuleLowerBoundFloor = "lower bound floor"
)

const DoublingFactor = 2.0

const FrictionStepDegrees = 15.0

const WaterHeadMetres = 3.0

type Report struct {
	Rule    string
	Pass    bool
	Message string
}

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
