package soil

import (
	"errors"
	"math"
	"testing"
)

func TestCoverDoublingDoublesActiveZeroCohesion(t *testing.T) {
	geom := Geometry{Overburden: 12, Diameter: 6.2}
	s := SoilParams{UnitWeight: 18.5, Cohesion: 0, PhiDeg: 20}
	base := ActivePressure(geom, s)
	doubled := ActivePressure(geom.ScaleCover(2), s)
	if got := doubled / base; math.Abs(got-2.0) > 1e-9 {
		t.Errorf("active pressure ratio after doubling cover = %.10f, want 2.0 (base %.4f kPa, doubled %.4f kPa)",
			got, base, doubled)
	}
}

func TestFrictionIncreaseLowersActivePressure(t *testing.T) {
	geom := Geometry{Overburden: 12, Diameter: 6.2}
	s := SoilParams{UnitWeight: 18.5, Cohesion: 20, PhiDeg: 20}
	kaLow, _ := RankineCoefficients(s.PhiDeg)
	low := ActivePressure(geom, s)

	highSoil := s.WithPhi(35)
	kaHigh, _ := RankineCoefficients(highSoil.PhiDeg)
	high := ActivePressure(geom, highSoil)

	if kaHigh >= kaLow {
		t.Errorf("K_a at phi=35 (%.6f) should be below K_a at phi=20 (%.6f)", kaHigh, kaLow)
	}
	if high >= low {
		t.Errorf("active at phi=35 (%.2f kPa) should be below active at phi=20 (%.2f kPa)", high, low)
	}
}

func TestRankineCoefficientsReciprocal(t *testing.T) {
	for _, phi := range []float64{0, 10, 20, 30, 40, 45} {
		ka, kp := RankineCoefficients(phi)
		if got := ka * kp; math.Abs(got-1.0) > 1e-9 {
			t.Errorf("phi=%.0f: K_a*K_p = %.10f, want 1", phi, got)
		}
	}
}

func TestInvalidSoilParametersRejected(t *testing.T) {
	okGeom := Geometry{Overburden: 12, Diameter: 6.2}
	okSoil := SoilParams{UnitWeight: 18.5, Cohesion: 20, PhiDeg: 20}
	cases := []struct {
		name string
		g    Geometry
		s    SoilParams
	}{
		{"zero overburden", Geometry{0, 6.2}, okSoil},
		{"negative overburden", Geometry{-3, 6.2}, okSoil},
		{"zero diameter", Geometry{12, 0}, okSoil},
		{"negative diameter", Geometry{12, -2}, okSoil},
		{"zero unit weight", okGeom, SoilParams{0, 20, 20}},
		{"negative unit weight", okGeom, SoilParams{-4, 20, 20}},
		{"negative cohesion", okGeom, SoilParams{18.5, -1, 20}},
		{"phi below zero", okGeom, SoilParams{18.5, 20, -5}},
		{"phi above forty five", okGeom, SoilParams{18.5, 20, 50}},
		{"nan cohesion", okGeom, SoilParams{18.5, math.NaN(), 20}},
		{"infinite overburden", Geometry{math.Inf(1), 6.2}, okSoil},
	}
	for _, tc := range cases {
		if err := Validate(tc.g, tc.s); err == nil {
			t.Errorf("%s: expected validation error", tc.name)
		}
	}
}

func TestValidateAcceptsBoundaryPhi(t *testing.T) {
	geom := Geometry{Overburden: 12, Diameter: 6.2}
	for _, phi := range []float64{0, 45} {
		if err := Validate(geom, SoilParams{18.5, 20, phi}); err != nil {
			t.Errorf("phi=%.0f should be a valid boundary: %v", phi, err)
		}
	}
}

func TestValidateWrapsSentinel(t *testing.T) {
	geom := Geometry{Overburden: 0, Diameter: 6.2}
	err := Validate(geom, SoilParams{18.5, 20, 20})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("validation error should wrap ErrInvalidInput, got %v", err)
	}
}

func TestStateAtDepthMatchesFacePressure(t *testing.T) {
	geom := Geometry{Overburden: 12, Diameter: 6.2}
	s := SoilParams{UnitWeight: 18.5, Cohesion: 20, PhiDeg: 20}
	state := StateAtDepth(geom, s, geom.Overburden)
	if math.Abs(state.VerticalKPa-18.5*12) > 1e-9 {
		t.Errorf("vertical stress %.4f kPa, want %.4f", state.VerticalKPa, 18.5*12)
	}
	active := ActivePressure(geom, s)
	if math.Abs(state.ActiveKPa-active) > 1e-9 {
		t.Errorf("active from state %.4f, want %.4f", state.ActiveKPa, active)
	}
}

func TestTensionCrackDepthZeroCohesion(t *testing.T) {
	geom := Geometry{Overburden: 12, Diameter: 6.2}
	s := SoilParams{UnitWeight: 18.5, Cohesion: 0, PhiDeg: 20}
	if got := TensionCrackDepth(geom, s); got != 0 {
		t.Errorf("cohesionless crack depth = %.4f m, want 0", got)
	}
}

func TestActiveResultantPositiveForClay(t *testing.T) {
	geom := Geometry{Overburden: 12, Diameter: 6.2}
	s := SoilParams{UnitWeight: 18.5, Cohesion: 20, PhiDeg: 20}
	r := ActiveResultant(geom, s)
	if r.Force <= 0 {
		t.Errorf("active resultant force = %.4f kN/m, want positive", r.Force)
	}
	if r.Depth <= 0 || r.Depth > geom.Overburden {
		t.Errorf("line of action %.4f m should lie within the cover", r.Depth)
	}
}

func TestFaceDistributionAverageBetweenBounds(t *testing.T) {
	geom := Geometry{Overburden: 12, Diameter: 6.2}
	s := SoilParams{UnitWeight: 18.5, Cohesion: 20, PhiDeg: 20}
	d := FaceDistribution(geom, s)
	if d.AveragePassive() <= d.AverageActive() {
		t.Errorf("passive average %.2f should exceed active average %.2f",
			d.AveragePassive(), d.AverageActive())
	}
	if d.Drop() <= 0 {
		t.Errorf("active pressure should grow downward (drop %.2f)", d.Drop())
	}
	if got := d.InterpolateActive(0); got != d.CrownActive {
		t.Errorf("interpolate at 0 = %.4f, want crown %.4f", got, d.CrownActive)
	}
	if got := d.InterpolateActive(1); got != d.InvertActive {
		t.Errorf("interpolate at 1 = %.4f, want invert %.4f", got, d.InvertActive)
	}
}
