package face

import "testing"

func TestComputeEnvelope(t *testing.T) {
	cases := []Params{clayCase(), clayCase().WithCover(1.2)}
	e, err := ComputeEnvelope(cases)
	if err != nil {
		t.Fatal(err)
	}
	if e.MaxLower <= e.MinLower {
		t.Fatalf("envelope = %+v", e)
	}
}

func TestRankByLower(t *testing.T) {
	results, err := RankByLower([]Params{clayCase().WithCover(1.5), clayCase()})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].LowerKPa > results[1].LowerKPa {
		t.Fatalf("rank = %+v", results)
	}
}

func TestMarginHeadroom(t *testing.T) {
	h, err := MarginHeadroom(clayCase())
	if err != nil || h <= 0 {
		t.Fatalf("headroom = %v err=%v", h, err)
	}
}
