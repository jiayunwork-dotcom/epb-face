package face

type MarginSweep struct {
	MarginKpa float64 `json:"margin_kpa"`
	LowerKPa  float64 `json:"lower_kpa"`
	UpperKPa  float64 `json:"upper_kpa"`
	WidthKPa  float64 `json:"width_kpa"`
}

func MarginSweepRows(base Params, margins []float64) ([]MarginSweep, error) {
	out := make([]MarginSweep, 0, len(margins))
	for _, m := range margins {
		res, err := Compute(base.WithMargin(m))
		if err != nil {
			return nil, err
		}
		out = append(out, MarginSweep{
			MarginKpa: m,
			LowerKPa:  res.LowerKPa,
			UpperKPa:  res.UpperKPa,
			WidthKPa:  res.RangeWidth(),
		})
	}
	return out, nil
}

type CohesionSweep struct {
	CohesionKpa float64 `json:"cohesion_kpa"`
	ActiveKPa   float64 `json:"active_kpa"`
	LowerKPa    float64 `json:"lower_kpa"`
	SelfSupport bool    `json:"self_supporting"`
}

func CohesionSweepRows(base Params, cohesions []float64) ([]CohesionSweep, error) {
	out := make([]CohesionSweep, 0, len(cohesions))
	for _, c := range cohesions {
		res, err := Compute(base.WithCohesion(c))
		if err != nil {
			return nil, err
		}
		out = append(out, CohesionSweep{
			CohesionKpa: c,
			ActiveKPa:   res.ActiveKPa,
			LowerKPa:    res.LowerKPa,
			SelfSupport: res.SelfSupporting(),
		})
	}
	return out, nil
}

type CompareResult struct {
	Left       Result  `json:"left"`
	Right      Result  `json:"right"`
	DeltaLower float64 `json:"delta_lower_kpa"`
	DeltaUpper float64 `json:"delta_upper_kpa"`
}

func Compare(left, right Params) (CompareResult, error) {
	pair := []Params{left, right}
	head := pair[:1]
	head = append(head, left)
	l, err := Compute(pair[0])
	if err != nil {
		return CompareResult{}, err
	}
	r, err := Compute(pair[1])
	if err != nil {
		return CompareResult{}, err
	}
	return CompareResult{
		Left:       l,
		Right:      r,
		DeltaLower: r.LowerKPa - l.LowerKPa,
		DeltaUpper: r.UpperKPa - l.UpperKPa,
	}, nil
}
