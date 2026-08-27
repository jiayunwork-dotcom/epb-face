package soil

import (
	"math"
	"testing"
)

func TestK0BetweenRankine(t *testing.T) {
	if err := K0BetweenRankine(30); err != nil {
		t.Fatal(err)
	}
	k0, err := AtRestK0(30)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(k0-(1-math.Sin(DegreesToRadians(30)))) > 1e-12 {
		t.Fatalf("K0=%g", k0)
	}
}

func TestTerzaghiBelowGeostatic(t *testing.T) {
	g := Geometry{Overburden: 12, Diameter: 6.2}
	p := SoilParams{UnitWeight: 18.5, Cohesion: 0, PhiDeg: 30}
	z := 12.0
	arch, err := TerzaghiVertical(g, p, z)
	if err != nil {
		t.Fatal(err)
	}
	geo := p.UnitWeight * z
	if arch >= geo {
		t.Fatalf("arching %g should be below γz=%g", arch, geo)
	}
	ratio, err := ArchingRatio(g, p, z)
	if err != nil {
		t.Fatal(err)
	}
	if ratio >= 1 {
		t.Fatalf("arching ratio %g", ratio)
	}
}

func TestDeepSiloAsymptoteFinite(t *testing.T) {
	g := Geometry{Overburden: 12, Diameter: 6.2}
	p := SoilParams{UnitWeight: 18.5, Cohesion: 0, PhiDeg: 30}
	deep, err := DeepSiloAsymptote(g, p)
	if err != nil {
		t.Fatal(err)
	}
	shallow, err := TerzaghiVertical(g, p, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if deep <= shallow {
		t.Fatalf("asymptote %g should exceed shallow %g", deep, shallow)
	}
	mid, err := TerzaghiVertical(g, p, 80)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(mid-deep)/deep > 0.05 {
		t.Fatalf("at 80 m should be near asymptote: %g vs %g", mid, deep)
	}
}
