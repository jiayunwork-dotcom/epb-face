package hydro

type Pressure struct {
	HeadM     float64
	KPa       float64
	AboveFace bool
	State     TableState
}

func Compute(t WaterTable, faceDepthM, gammaW float64) Pressure {
	head := 0.0
	state := BelowFace
	if t.Present {
		state = StateAboveFace(faceDepthM, t.DepthM)
		head = HeadAboveFace(faceDepthM, t.DepthM)
	}
	return Pressure{
		HeadM:     head,
		KPa:       gammaW * head,
		AboveFace: head > 0,
		State:     state,
	}
}

func PressureHead(kPa, gammaW float64) float64 {
	if gammaW == 0 {
		return 0
	}
	return kPa / gammaW
}

func (p Pressure) Delta(other Pressure) float64 {
	return p.KPa - other.KPa
}
