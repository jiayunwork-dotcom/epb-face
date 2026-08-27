package tolerance

import (
	"testing"

	"epb-face/internal/face"
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

func clayCase() face.Params {
	return face.Params{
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

func TestCoverSensitivity(t *testing.T) {
	r, err := CoverSensitivity(clayCase(), 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 2 || MaxAbsLowerDelta(r) <= 0 {
		t.Fatalf("report = %+v", r)
	}
}

func TestPhiSensitivity(t *testing.T) {
	r, err := PhiSensitivity(clayCase(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 2 {
		t.Fatalf("items = %d", len(r.Items))
	}
}
