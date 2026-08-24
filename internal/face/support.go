package face

// Result is the computed support-pressure report for one case.
type Result struct {
	// Name mirrors the case label.
	Name string `json:"case"`
	// Ka is the active earth pressure coefficient.
	Ka float64 `json:"ka"`
	// Kp is the passive earth pressure coefficient.
	Kp float64 `json:"kp"`
	// ActiveKPa is the raw Rankine active pressure sigma_a. It may be
	// negative when cohesion alone holds the face.
	ActiveKPa float64 `json:"active_kpa"`
	// PassiveKPa is the raw Rankine passive pressure sigma_p.
	PassiveKPa float64 `json:"passive_kpa"`
	// WaterKPa is the pore-water pressure u on the face.
	WaterKPa float64 `json:"water_kpa"`
	// MarginKpa is the safety margin applied to both bounds.
	MarginKpa float64 `json:"margin_kpa"`
	// LowerKPa is the recommended lower bound of the support range.
	LowerKPa float64 `json:"lower_kpa"`
	// UpperKPa is the recommended upper bound of the support range.
	UpperKPa float64 `json:"upper_kpa"`
}

// RangeWidth returns the width of the recommended range in kPa.
func (r Result) RangeWidth() float64 {
	return r.UpperKPa - r.LowerKPa
}

// WaterActive reports whether pore water contributes to the support.
func (r Result) WaterActive() bool {
	return r.WaterKPa > 0
}

// SelfSupporting reports whether the raw active pressure is negative,
// meaning the soil cohesion alone prevents inward collapse.
func (r Result) SelfSupporting() bool {
	return r.ActiveKPa < 0
}

// LowerWithoutWater returns the lower bound before the water pressure is
// added, i.e. the soil-and-margin part of the recommendation.
func (r Result) LowerWithoutWater() float64 {
	return r.LowerKPa - r.WaterKPa
}

// Summary is a small derived-data view of a Result.
type Summary struct {
	// RangeWidthKPa is UpperKPa - LowerKPa.
	RangeWidthKPa float64
	// ActiveShareKPa is the active-pressure part of the lower bound,
	// floored at zero.
	ActiveShareKPa float64
	// WaterShareKPa is the water-pressure part of the lower bound.
	WaterShareKPa float64
	// MarginShareKPa is the margin part of the lower bound.
	MarginShareKPa float64
	// SelfSupporting mirrors Result.SelfSupporting.
	SelfSupporting bool
}

// Summarize derives secondary quantities from a Result.
func Summarize(r Result) Summary {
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
