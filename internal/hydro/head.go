package hydro

type TableState int

const (
	BelowFace TableState = iota
	AtFace
	AboveFace
)

func (s TableState) String() string {
	switch s {
	case BelowFace:
		return "below face"
	case AtFace:
		return "at face"
	case AboveFace:
		return "above face"
	default:
		return "unknown"
	}
}

func StateAboveFace(faceDepthM, tableDepthM float64) TableState {
	switch {
	case tableDepthM < faceDepthM:
		return AboveFace
	case tableDepthM == faceDepthM:
		return AtFace
	default:
		return BelowFace
	}
}

func HeadAboveFace(faceDepthM, tableDepthM float64) float64 {
	if tableDepthM >= faceDepthM {
		return 0
	}
	return faceDepthM - tableDepthM
}
