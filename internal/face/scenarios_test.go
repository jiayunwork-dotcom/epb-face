package face

import "testing"

func TestScenarioNames(t *testing.T) {
	if err := ValidateScenarioName("clay-12m"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateScenarioName("missing"); err == nil {
		t.Fatal()
	}
	p := ParamsFromScenario("sand-dry")
	if p.Soil.PhiDeg != 32 {
		t.Fatal()
	}
}
