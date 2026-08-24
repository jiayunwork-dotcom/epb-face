package face

import (
	"math"
	"testing"

	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

// clayCase is the bundled clay-12m example: 12 m of clayey soil, water
// table 3 m above the face, 20 kPa safety margin.
func clayCase() Params {
	return Params{
		Name: "clay",
		Geometry: soil.Geometry{
			Overburden: 12,
			Diameter:   6.2,
		},
		Soil: soil.SoilParams{
			UnitWeight: 18.5,
			Cohesion:   20,
			PhiDeg:     20,
		},
		Water:           hydro.WaterTable{Present: true, DepthM: 9},
		WaterUnitWeight: 9.81,
		MarginKpa:       20,
	}
}

func TestWaterTableAboveFaceRaisesTotalByHead(t *testing.T) {
	under := clayCase()
	under.Water = hydro.WaterTable{Present: true, DepthM: 15} // below the face
	over := clayCase()                                        // table at 9 m, above the face

	underRes, err := Compute(under)
	if err != nil {
		t.Fatalf("compute under: %v", err)
	}
	overRes, err := Compute(over)
	if err != nil {
		t.Fatalf("compute over: %v", err)
	}

	wantU := hydro.Compute(over.Water, over.Geometry.Overburden, over.WaterUnitWeight).KPa
	delta := overRes.LowerKPa - underRes.LowerKPa
	if math.Abs(delta-wantU) > 1e-9 {
		t.Errorf("total pressure rise = %.6f kPa, want u = %.6f kPa", delta, wantU)
	}
	if overRes.WaterKPa <= 0 {
		t.Errorf("water pressure should appear when the table is above the face")
	}
}

func TestLowerBoundRisesWithThickerCover(t *testing.T) {
	base := clayCase()
	thicker := base.WithCover(1.5)

	baseRes, err := Compute(base)
	if err != nil {
		t.Fatalf("compute base: %v", err)
	}
	thickRes, err := Compute(thicker)
	if err != nil {
		t.Fatalf("compute thicker: %v", err)
	}

	if thickRes.LowerKPa <= baseRes.LowerKPa {
		t.Errorf("lower bound %.2f should be above %.2f for a thicker cover",
			thickRes.LowerKPa, baseRes.LowerKPa)
	}
}

func TestMarginIncludedInSupport(t *testing.T) {
	p := clayCase()
	res, err := Compute(p)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}

	wantLower := res.ActiveKPa + res.WaterKPa + p.MarginKpa
	if math.Abs(res.LowerKPa-wantLower) > 1e-9 {
		t.Errorf("lower bound = %.6f kPa, want sigma_a+u+margin = %.6f kPa",
			res.LowerKPa, wantLower)
	}
	if math.Abs(res.UpperKPa-res.PassiveKPa-res.WaterKPa-p.MarginKpa) > 1e-9 {
		t.Errorf("upper bound = %.6f kPa, want sigma_p+u+margin", res.UpperKPa)
	}
}

func TestRecommendLowerBoundUsesActiveNotPassive(t *testing.T) {
	lowPhi := clayCase()
	highPhi := lowPhi.WithPhi(35)

	lowRes, err := Compute(lowPhi)
	if err != nil {
		t.Fatalf("compute low phi: %v", err)
	}
	highRes, err := Compute(highPhi)
	if err != nil {
		t.Fatalf("compute high phi: %v", err)
	}

	// The lower bound must track the active pressure: raising phi lowers
	// Ka and therefore lowers the lower bound. If the passive pressure
	// were used as the lower bound, the direction would be reversed.
	if highRes.Ka >= lowRes.Ka {
		t.Errorf("Ka should drop when phi rises (%.4f -> %.4f)", lowRes.Ka, highRes.Ka)
	}
	if highRes.LowerKPa >= lowRes.LowerKPa {
		t.Errorf("lower bound %.2f should be below %.2f when phi rises (active tracking)",
			highRes.LowerKPa, lowRes.LowerKPa)
	}
	if highRes.PassiveKPa <= lowRes.PassiveKPa {
		t.Errorf("passive pressure should rise when phi rises (%.2f -> %.2f)",
			lowRes.PassiveKPa, highRes.PassiveKPa)
	}
}

func TestRecommendUpperBoundUsesPassive(t *testing.T) {
	p := clayCase()
	res, err := Compute(p)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}

	water := hydro.Compute(p.Water, p.Geometry.Overburden, p.WaterUnitWeight)
	wantUpper := res.PassiveKPa + water.KPa + p.MarginKpa
	if math.Abs(res.UpperKPa-wantUpper) > 1e-9 {
		t.Errorf("upper bound = %.6f kPa, want sigma_p+u+margin = %.6f kPa",
			res.UpperKPa, wantUpper)
	}
	if res.UpperKPa <= res.LowerKPa {
		t.Errorf("upper bound %.2f should exceed lower bound %.2f",
			res.UpperKPa, res.LowerKPa)
	}
}

func TestWaterStepCrossPackageExact(t *testing.T) {
	under := clayCase()
	under.Water = hydro.WaterTable{Present: true, DepthM: 20} // below the face
	over := clayCase()                                        // table at 9 m, above the face

	underRes, err := Compute(under)
	if err != nil {
		t.Fatalf("compute under: %v", err)
	}
	overRes, err := Compute(over)
	if err != nil {
		t.Fatalf("compute over: %v", err)
	}

	u := hydro.Compute(over.Water, over.Geometry.Overburden, over.WaterUnitWeight).KPa
	if math.Abs(overRes.WaterKPa-u) > 1e-9 {
		t.Errorf("result water u = %.6f kPa, want hydro u = %.6f kPa",
			overRes.WaterKPa, u)
	}
	if math.Abs(overRes.LowerKPa-underRes.LowerKPa-u) > 1e-9 {
		t.Errorf("lower bound rise = %.6f kPa, want u = %.6f kPa",
			overRes.LowerKPa-underRes.LowerKPa, u)
	}
	if math.Abs(overRes.UpperKPa-underRes.UpperKPa-u) > 1e-9 {
		t.Errorf("upper bound rise = %.6f kPa, want u = %.6f kPa",
			overRes.UpperKPa-underRes.UpperKPa, u)
	}
}

func TestRangeScalesTogetherWithCover(t *testing.T) {
	p := clayCase()
	p.Soil = p.Soil.WithCohesion(0)
	p.MarginKpa = 0
	p.Water = hydro.Dry()

	baseRes, err := Compute(p)
	if err != nil {
		t.Fatalf("compute base: %v", err)
	}
	dRes, err := Compute(p.WithCover(2))
	if err != nil {
		t.Fatalf("compute doubled: %v", err)
	}

	if math.Abs(dRes.ActiveKPa/baseRes.ActiveKPa-2) > 1e-9 {
		t.Errorf("active ratio = %.6f, want 2", dRes.ActiveKPa/baseRes.ActiveKPa)
	}
	if math.Abs(dRes.LowerKPa/baseRes.LowerKPa-2) > 1e-9 {
		t.Errorf("lower bound ratio = %.6f, want 2", dRes.LowerKPa/baseRes.LowerKPa)
	}
	if math.Abs(dRes.UpperKPa/baseRes.UpperKPa-2) > 1e-9 {
		t.Errorf("upper bound ratio = %.6f, want 2", dRes.UpperKPa/baseRes.UpperKPa)
	}
}

func TestComputeRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Params)
	}{
		{"zero cover", func(p *Params) { p.Geometry.Overburden = 0 }},
		{"negative unit weight", func(p *Params) { p.Soil.UnitWeight = -1 }},
		{"phi above forty five", func(p *Params) { p.Soil.PhiDeg = 50 }},
		{"zero diameter", func(p *Params) { p.Geometry.Diameter = 0 }},
		{"negative margin", func(p *Params) { p.MarginKpa = -5 }},
		{"zero gamma_w with water", func(p *Params) { p.WaterUnitWeight = 0 }},
	}
	for _, tc := range cases {
		p := clayCase()
		tc.mutate(&p)
		if _, err := Compute(p); err == nil {
			t.Errorf("%s: expected error from Compute", tc.name)
		}
	}
}

func TestNegativeActiveSelfSupportingLowerBound(t *testing.T) {
	p := clayCase()
	p.Soil = p.Soil.WithCohesion(200) // very stiff clay: sigma_a goes negative

	res, err := Compute(p)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	if res.ActiveKPa >= 0 {
		t.Errorf("expected a negative raw active pressure, got %.2f kPa", res.ActiveKPa)
	}
	want := res.WaterKPa + res.MarginKpa
	if math.Abs(res.LowerKPa-want) > 1e-9 {
		t.Errorf("self-supporting lower bound = %.6f kPa, want u+margin = %.6f kPa",
			res.LowerKPa, want)
	}
}

func TestRunAllCrossRulesPass(t *testing.T) {
	reports, err := RunAll(clayCase())
	if err != nil {
		t.Fatalf("RunAll: %v", err)
	}
	if len(reports) != 5 {
		t.Fatalf("expected 5 cross reports, got %d", len(reports))
	}
	for _, rep := range reports {
		if !rep.Pass {
			t.Errorf("cross rule %q failed: %s", rep.Rule, rep.Message)
		}
	}
}

func TestCoverSweepRowsMonotonic(t *testing.T) {
	rows, err := CoverSweepRows(clayCase(), []float64{1, 1.5, 2})
	if err != nil {
		t.Fatalf("CoverSweepRows: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	for i := 1; i < len(rows); i++ {
		if rows[i].LowerKPa <= rows[i-1].LowerKPa {
			t.Errorf("lower bound should rise across the sweep (row %d: %.2f -> %.2f)",
				i, rows[i-1].LowerKPa, rows[i].LowerKPa)
		}
		if rows[i].UpperKPa <= rows[i-1].UpperKPa {
			t.Errorf("upper bound should rise across the sweep (row %d: %.2f -> %.2f)",
				i, rows[i-1].UpperKPa, rows[i].UpperKPa)
		}
	}
}

func TestPhiSweepRowsActiveFalls(t *testing.T) {
	rows, err := PhiSweepRows(clayCase(), []float64{20, 30, 35})
	if err != nil {
		t.Fatalf("PhiSweepRows: %v", err)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i].ActiveKPa >= rows[i-1].ActiveKPa {
			t.Errorf("active pressure should fall when phi rises (row %d: %.2f -> %.2f)",
				i, rows[i-1].ActiveKPa, rows[i].ActiveKPa)
		}
	}
}

func TestWaterHeadSweepRowsGrowWithHead(t *testing.T) {
	rows, err := WaterHeadSweepRows(clayCase(), []float64{0, 1, 3})
	if err != nil {
		t.Fatalf("WaterHeadSweepRows: %v", err)
	}
	if rows[0].WaterKPa != 0 {
		t.Errorf("zero head must give u = 0, got %.4f kPa", rows[0].WaterKPa)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i].WaterKPa <= rows[i-1].WaterKPa {
			t.Errorf("water pressure should grow with head (row %d: %.2f -> %.2f)",
				i, rows[i-1].WaterKPa, rows[i].WaterKPa)
		}
	}
}

func TestComputeDryCohesionlessExactNumbers(t *testing.T) {
	p := clayCase()
	p.Soil = p.Soil.WithCohesion(0)
	p.MarginKpa = 0
	p.Water = hydro.Dry()

	res, err := Compute(p)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	ka, _ := soil.RankineCoefficients(p.Soil.PhiDeg)
	wantActive := ka * p.Soil.UnitWeight * p.Geometry.Overburden
	if math.Abs(res.ActiveKPa-wantActive) > 1e-9 {
		t.Errorf("active = %.6f kPa, want %.6f kPa", res.ActiveKPa, wantActive)
	}
	if res.WaterKPa != 0 {
		t.Errorf("dry cohesionless case must have u = 0, got %.4f kPa", res.WaterKPa)
	}
	if math.Abs(res.LowerKPa-wantActive) > 1e-9 {
		t.Errorf("lower = %.6f kPa, want active %.6f kPa", res.LowerKPa, wantActive)
	}
}
