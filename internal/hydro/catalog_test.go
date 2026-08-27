package hydro

import "testing"

func TestPressureTable(t *testing.T) {
	rows := PressureTable(9.81, []float64{0, 1, 3})
	if len(rows) != 3 || rows[2].KPa <= rows[0].KPa {
		t.Fatalf("%v", rows)
	}
}

func TestStandardHeadScenarios(t *testing.T) {
	s := StandardHeadScenarios()
	if len(s) < 3 {
		t.Fatal()
	}
}
