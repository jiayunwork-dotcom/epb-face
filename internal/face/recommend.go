package face

func RecommendRange(activeKPa, passiveKPa, waterKPa, marginKpa float64) (lower, upper float64) {
	floor := activeKPa
	if floor < 0 {
		floor = 0
	}
	lower = floor + waterKPa + marginKpa
	upper = passiveKPa + waterKPa + marginKpa
	return lower, upper
}

func ClampActive(activeKPa float64) float64 {
	if activeKPa < 0 {
		return 0
	}
	return activeKPa
}
