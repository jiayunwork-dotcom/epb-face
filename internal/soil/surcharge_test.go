package soil

import "testing"

func TestSurchargeDecaysWithDepth(t *testing.T) {
	g := Geometry{Overburden: 12, Diameter: 6.2}
	p := SoilParams{UnitWeight: 18.5, Cohesion: 0, PhiDeg: 30}
	if err := SurchargeDecaysWithDepth(g, p, 40); err != nil {
		t.Fatal(err)
	}
	if err := ZeroSurchargeMatchesBare(g, p, 12); err != nil {
		t.Fatal(err)
	}
}
