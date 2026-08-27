package face

import "testing"

func TestMarginSweepRows(t *testing.T) {
	p := ParamsFromScenario("clay-12m")
	rows, err := MarginSweepRows(p, []float64{10, 20, 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[2].LowerKPa <= rows[0].LowerKPa {
		t.Fatalf("%v", rows)
	}
}

func TestCohesionSweepRows(t *testing.T) {
	p := ParamsFromScenario("clay-12m")
	rows, err := CohesionSweepRows(p, []float64{5, 20, 40})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatal()
	}
}

func TestCompareCases(t *testing.T) {
	left := ParamsFromScenario("clay-12m")
	right := left.WithCover(2)
	cmp, err := Compare(left, right)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.DeltaLower <= 0 {
		t.Fatalf("%v", cmp)
	}
}
