package hydro

func PressureAtDepth(depthM, tableDepthM, gammaW float64, present bool) float64 {
	if !present {
		return 0
	}
	head := depthM - tableDepthM
	if head < 0 {
		head = 0
	}
	return gammaW * head
}

func TableDepthForHead(faceDepthM, headM float64) float64 {
	return faceDepthM - headM
}

type Gradient struct {
	KPaPerM float64
}

func NewGradient(unitWeight float64) Gradient {
	return Gradient{KPaPerM: unitWeight}
}

func (g Gradient) Over(heightM float64) float64 {
	return g.KPaPerM * heightM
}

func (g Gradient) HeadOf(pKPa float64) float64 {
	if g.KPaPerM == 0 {
		return 0
	}
	return pKPa / g.KPaPerM
}
