package hydro

// Pressure is the pore-water pressure acting on the excavation face.
type Pressure struct {
	// HeadM is the height of the water column standing on the face,
	// in metres. It is zero for a dry table or a table at/below the
	// face.
	HeadM float64
	// KPa is the pore-water pressure u = gamma_w * HeadM, in kPa.
	KPa float64
	// AboveFace reports whether the table sits strictly above the
	// face, i.e. whether water contributes at all.
	AboveFace bool
	// State is the coarse classification of the table position.
	State TableState
}

// Compute evaluates the water pressure on the excavation face at
// faceDepthM for a given table and water unit weight gammaW.
//
// A dry table always yields a zero pressure. A present table that sits
// at or below the face also yields a zero pressure; only a table above
// the face produces u = gamma_w * h_w.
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

// PressureHead converts a pressure in kPa back into a head of water in
// metres, u / gamma_w. It is the inverse of the hydrostatic relation.
func PressureHead(kPa, gammaW float64) float64 {
	if gammaW == 0 {
		return 0
	}
	return kPa / gammaW
}

// Delta returns the signed pressure difference between the wet and the
// dry pressure states, in kPa.
func (p Pressure) Delta(other Pressure) float64 {
	return p.KPa - other.KPa
}
