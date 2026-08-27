package face

type BatchItem struct {
	Name   string `json:"name"`
	Result Result `json:"result"`
	Error  string `json:"error,omitempty"`
}

func ComputeBatch(cases []Params) []BatchItem {
	out := make([]BatchItem, 0, len(cases))
	for _, p := range cases {
		res, err := Compute(p)
		if err != nil {
			out = append(out, BatchItem{Name: p.Name, Error: err.Error()})
			continue
		}
		out = append(out, BatchItem{Name: p.Name, Result: res})
	}
	return out
}

func ComputeScenarioBatch(names []string) []BatchItem {
	cases := make([]Params, 0, len(names))
	for _, n := range names {
		cases = append(cases, ParamsFromScenario(n))
	}
	return ComputeBatch(cases)
}

func SummarizeBatch(items []BatchItem) struct {
	OK       int     `json:"ok"`
	Fail     int     `json:"fail"`
	MinLower float64 `json:"min_lower_kpa"`
	MaxUpper float64 `json:"max_upper_kpa"`
} {
	s := struct {
		OK       int     `json:"ok"`
		Fail     int     `json:"fail"`
		MinLower float64 `json:"min_lower_kpa"`
		MaxUpper float64 `json:"max_upper_kpa"`
	}{MinLower: 1e18}
	for _, it := range items {
		if it.Error != "" {
			s.Fail++
			continue
		}
		s.OK++
		if it.Result.LowerKPa < s.MinLower {
			s.MinLower = it.Result.LowerKPa
		}
		if it.Result.UpperKPa > s.MaxUpper {
			s.MaxUpper = it.Result.UpperKPa
		}
	}
	if s.OK == 0 {
		s.MinLower = 0
	}
	return s
}
