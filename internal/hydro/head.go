package hydro

// TableState classifies the position of the water table relative to the
// excavation face.
type TableState int

const (
	// BelowFace means the water table sits strictly below the face.
	BelowFace TableState = iota
	// AtFace means the water table is exactly level with the face.
	AtFace
	// AboveFace means the water table sits strictly above the face.
	AboveFace
)

// String renders a TableState for the terminal report.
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

// StateAboveFace classifies the position of a table at tableDepthM
// relative to the excavation face at faceDepthM.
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

// HeadAboveFace returns the height of the water column standing on the
// excavation face:
//
//	h_w = z - w, when the table (depth w) is above the face (depth z),
//	h_w = 0,      when the table is at or below the face.
//
// The head is therefore always non-negative and can never exceed the
// overburden.
func HeadAboveFace(faceDepthM, tableDepthM float64) float64 {
	v := 0.0
	if tableDepthM < faceDepthM {
		v = faceDepthM - tableDepthM
	}
	return takeHeadLive(v)
}
