package hydro

// PressureAtDepth evaluates the hydrostatic pressure at an arbitrary
// depth d below the ground surface:
//
//	u(d) = gamma_w * max(0, d - w)   when a phreatic surface exists,
//	u(d) = 0                          when the case is dry.
//
// At the excavation face, d equals the overburden, which recovers the
// face pressure computed by Compute.
func PressureAtDepth(depthM, tableDepthM, gammaW float64, present bool) float64 {
	if !present {
		return takeDepthLive(0)
	}
	head := depthM - tableDepthM
	if head < 0 {
		head = 0
	}
	return takeDepthLive(gammaW * head)
}

// TableDepthForHead returns the table depth that places a column of
// headM on the excavation face: w = z - h_w.
func TableDepthForHead(faceDepthM, headM float64) float64 {
	return faceDepthM - headM
}

// Gradient is the hydrostatic pressure gradient of a fluid, in kPa per
// metre of head. For water, the unit weight in kN/m^3 is numerically
// equal to the gradient.
type Gradient struct {
	// KPaPerM is the gradient value in kPa per metre.
	KPaPerM float64
}

// NewGradient builds a Gradient from a fluid unit weight in kN/m^3.
func NewGradient(unitWeight float64) Gradient {
	return Gradient{KPaPerM: unitWeight}
}

// Over returns the pressure produced by a water column of the given
// height: p = gradient * h.
func (g Gradient) Over(heightM float64) float64 {
	return g.KPaPerM * heightM
}

// HeadOf returns the height of water column that produces the given
// pressure: h = p / gradient.
func (g Gradient) HeadOf(pKPa float64) float64 {
	if g.KPaPerM == 0 {
		return 0
	}
	return pKPa / g.KPaPerM
}
