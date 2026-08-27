package store

import (
	"path/filepath"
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

func TestWriteReadStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	cases := []face.Params{clayCase()}
	if err := WriteFile(path, cases); err != nil {
		t.Fatal(err)
	}
	f, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Records) != 1 || f.Records[0].LowerKPa <= 0 {
		t.Fatalf("records = %+v", f.Records)
	}
}

func TestVerifyFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "verify.json")
	cases := []face.Params{clayCase()}
	if err := WriteFile(path, cases); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(path, cases, 1e-9); err != nil {
		t.Fatal(err)
	}
}
