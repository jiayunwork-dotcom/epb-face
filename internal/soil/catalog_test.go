package soil

import "testing"

func TestRankineTable(t *testing.T) {
	rows := RankineTable([]float64{20, 30}, DefaultClayProfile())
	if len(rows) != 2 || rows[1].Ka >= rows[0].Ka {
		t.Fatalf("%v", rows)
	}
}

func TestDepthStressTable(t *testing.T) {
	rows := DepthStressTable(DefaultClayProfile(), []float64{0, 6, 12})
	if len(rows) != 3 || rows[2].VerticalKPa <= rows[0].VerticalKPa {
		t.Fatalf("%v", rows)
	}
}
