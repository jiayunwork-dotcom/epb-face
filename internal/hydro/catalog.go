package hydro

type HeadScenario struct {
	Name   string  `json:"name"`
	HeadM  float64 `json:"head_m"`
	GammaW float64 `json:"gamma_w"`
}

func StandardHeadScenarios() []HeadScenario {
	return []HeadScenario{
		{Name: "dry", HeadM: 0, GammaW: 9.81},
		{Name: "shallow", HeadM: 1, GammaW: 9.81},
		{Name: "moderate", HeadM: 3, GammaW: 9.81},
		{Name: "deep", HeadM: 6, GammaW: 9.81},
	}
}

func PressureTable(gammaW float64, heads []float64) []struct {
	HeadM float64 `json:"head_m"`
	KPa   float64 `json:"kpa"`
} {
	out := make([]struct {
		HeadM float64 `json:"head_m"`
		KPa   float64 `json:"kpa"`
	}, 0, len(heads))
	for _, h := range heads {
		out = append(out, struct {
			HeadM float64 `json:"head_m"`
			KPa   float64 `json:"kpa"`
		}{HeadM: h, KPa: gammaW * h})
	}
	return out
}
