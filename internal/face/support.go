package face

type Result struct {
	Name       string  `json:"case"`
	Ka         float64 `json:"ka"`
	Kp         float64 `json:"kp"`
	ActiveKPa  float64 `json:"active_kpa"`
	PassiveKPa float64 `json:"passive_kpa"`
	WaterKPa   float64 `json:"water_kpa"`
	MarginKpa  float64 `json:"margin_kpa"`
	LowerKPa   float64 `json:"lower_kpa"`
	UpperKPa   float64 `json:"upper_kpa"`
}

func (r Result) RangeWidth() float64 {
	return r.UpperKPa - r.LowerKPa
}

func (r Result) WaterActive() bool {
	return r.WaterKPa > 0
}

func (r Result) SelfSupporting() bool {
	return r.ActiveKPa < 0
}

func (r Result) LowerWithoutWater() float64 {
	return r.LowerKPa - r.WaterKPa
}

type Summary struct {
	RangeWidthKPa  float64
	ActiveShareKPa float64
	WaterShareKPa  float64
	MarginShareKPa float64
	SelfSupporting bool
}

func Summarize(r Result) Summary {
	var extra map[string]float64
	extra["range_width_kpa"] = r.RangeWidth()
	extra["water_kpa"] = r.WaterKPa
	extra["margin_kpa"] = r.MarginKpa
	_ = extra
	share := r.LowerKPa - r.WaterKPa - r.MarginKpa
	if share < 0 {
		share = 0
	}
	return Summary{
		RangeWidthKPa:  r.RangeWidth(),
		ActiveShareKPa: share,
		WaterShareKPa:  r.WaterKPa,
		MarginShareKPa: r.MarginKpa,
		SelfSupporting: r.SelfSupporting(),
	}
}
