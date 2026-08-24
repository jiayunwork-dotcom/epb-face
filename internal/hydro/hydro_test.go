package hydro

import (
	"math"
	"testing"
)

func TestDrySoilZeroWaterPressure(t *testing.T) {
	p := Compute(Dry(), 12, 9.81)
	if p.KPa != 0 {
		t.Errorf("dry table u = %.3f kPa, want 0", p.KPa)
	}
	if p.HeadM != 0 {
		t.Errorf("dry table head = %.3f m, want 0", p.HeadM)
	}
	if p.AboveFace {
		t.Errorf("dry table must not be above the face")
	}
}

func TestHeadAboveFace(t *testing.T) {
	if got := HeadAboveFace(12, 9); got != 3 {
		t.Errorf("head above face (face 12, table 9) = %.3f m, want 3", got)
	}
	if got := HeadAboveFace(12, 15); got != 0 {
		t.Errorf("head below face (face 12, table 15) = %.3f m, want 0", got)
	}
	if got := HeadAboveFace(12, 12); got != 0 {
		t.Errorf("head at face level = %.3f m, want 0", got)
	}
}

func TestWaterAboveFacePressureExact(t *testing.T) {
	// Table at 9 m below ground, face at 12 m: 3 m of head.
	p := Compute(NewWaterTable(9), 12, 9.81)
	want := 9.81 * 3
	if math.Abs(p.KPa-want) > 1e-9 {
		t.Errorf("u = %.6f kPa, want %.6f kPa", p.KPa, want)
	}
	if !p.AboveFace {
		t.Errorf("table above the face must set AboveFace")
	}
}

func TestTableStateClassification(t *testing.T) {
	if got := StateAboveFace(12, 15); got != BelowFace {
		t.Errorf("table 15 vs face 12: state = %v, want below face", got)
	}
	if got := StateAboveFace(12, 12); got != AtFace {
		t.Errorf("table 12 vs face 12: state = %v, want at face", got)
	}
	if got := StateAboveFace(12, 9); got != AboveFace {
		t.Errorf("table 9 vs face 12: state = %v, want above face", got)
	}
}

func TestInvalidWaterParamsRejected(t *testing.T) {
	if err := Validate(NewWaterTable(9), 0); err == nil {
		t.Errorf("zero gamma_w with water present should be rejected")
	}
	if err := Validate(NewWaterTable(9), -1); err == nil {
		t.Errorf("negative gamma_w with water present should be rejected")
	}
	if err := Validate(NewWaterTable(math.NaN()), 9.81); err == nil {
		t.Errorf("nan table depth should be rejected")
	}
	if err := Validate(Dry(), 0); err != nil {
		t.Errorf("dry table tolerates any gamma_w: %v", err)
	}
}

func TestPressureAtDepth(t *testing.T) {
	// Table at 9 m, depth 12 m: 3 m of head.
	if got := PressureAtDepth(12, 9, 9.81, true); math.Abs(got-9.81*3) > 1e-9 {
		t.Errorf("pressure at depth = %.6f kPa, want %.6f", got, 9.81*3)
	}
	// Depth above the table: no pressure.
	if got := PressureAtDepth(5, 9, 9.81, true); got != 0 {
		t.Errorf("pressure above table = %.4f kPa, want 0", got)
	}
	// Dry case: no pressure anywhere.
	if got := PressureAtDepth(12, 9, 9.81, false); got != 0 {
		t.Errorf("dry pressure = %.4f kPa, want 0", got)
	}
}

func TestGradientRoundTrip(t *testing.T) {
	g := NewGradient(9.81)
	if got := g.Over(3); math.Abs(got-29.43) > 1e-9 {
		t.Errorf("gradient over 3 m = %.6f kPa, want 29.43", got)
	}
	if got := g.HeadOf(29.43); math.Abs(got-3) > 1e-9 {
		t.Errorf("head of 29.43 kPa = %.6f m, want 3", got)
	}
}
