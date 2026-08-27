package face

import (
	"math"
	"testing"
)

func TestVolumeLossAtActiveEqualsOne(t *testing.T) {
	if err := VolumeLossAtActiveEqualsOne(2); err != nil {
		t.Fatal(err)
	}
}

func TestVolumeLossDecreasesWithSupport(t *testing.T) {
	p := clayCase()
	res, err := Compute(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := VolumeLossDecreasesWithSupport(res.ActiveKPa, res.LowerKPa, res.UpperKPa, 1.5); err != nil {
		t.Fatal(err)
	}
	lo, _ := VolumeLossRatio(res.ActiveKPa, res.LowerKPa, 1.5)
	hi, _ := VolumeLossRatio(res.ActiveKPa, res.UpperKPa, 1.5)
	if hi >= lo {
		t.Fatalf("VL lower=%g upper=%g", lo, hi)
	}
}

func TestDryVersusSeepage(t *testing.T) {
	dry, wet, err := DryVersusSeepage(clayCase())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(dry-wet) > 1e-9 {
		t.Fatalf("effective support mismatch dry=%g wet=%g", dry, wet)
	}
	if wet <= 0 {
		t.Fatal("effective support should stay positive")
	}
}
