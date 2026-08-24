package face

// RecommendRange assembles the recommended support-pressure range from
// the Rankine pressures, the pore-water pressure and the safety margin:
//
//	lower = max(0, sigma_a) + u + margin
//	upper = sigma_p + u + margin
//
// The active pressure is floored at zero: a negative sigma_a means the
// soil is self-supporting against inward collapse, so the lower bound
// only has to carry the water and the margin. The passive pressure is
// never floored because sigma_p is always positive.
//
// The same water pressure and margin shift both bounds, so a change in
// either one moves the whole recommended range without changing its
// width.
func RecommendRange(activeKPa, passiveKPa, waterKPa, marginKpa float64) (lower, upper float64) {
	floor := activeKPa
	if floor < 0 {
		floor = 0
	}
	lower = floor + waterKPa + marginKpa
	upper = passiveKPa + waterKPa + marginKpa
	return lower, upper
}

// ClampActive returns the active pressure used in the lower bound,
// i.e. max(0, sigma_a). It is exported so callers can inspect the
// flooring decision separately from the range assembly.
func ClampActive(activeKPa float64) float64 {
	if activeKPa < 0 {
		return 0
	}
	return activeKPa
}
