package soil

// Distribution describes the Rankine pressures at two reference depths
// of the excavation face:
//
//   - the crown, at the overburden depth z (the top of the face), and
//   - the invert, at the overburden depth plus the diameter z + D (the
//     bottom of the face).
//
// Both pressures are raw Rankine values; negative active pressures mean
// a self-supporting soil at that depth.
type Distribution struct {
	// CrownActive is the active pressure at the crown, in kPa.
	CrownActive float64
	// InvertActive is the active pressure at the invert, in kPa.
	InvertActive float64
	// CrownPassive is the passive pressure at the crown, in kPa.
	CrownPassive float64
	// InvertPassive is the passive pressure at the invert, in kPa.
	InvertPassive float64
}

// FaceDistribution evaluates the Rankine active and passive pressures at
// the crown and the invert of the face.
func FaceDistribution(g Geometry, p SoilParams) Distribution {
	crown := StateAtDepth(g, p, g.Overburden)
	invert := StateAtDepth(g, p, g.Overburden+g.Diameter)
	return Distribution{
		CrownActive:   crown.ActiveKPa,
		InvertActive:  invert.ActiveKPa,
		CrownPassive:  crown.PassiveKPa,
		InvertPassive: invert.PassiveKPa,
	}
}

// AverageActive returns the trapezoidal mean of the crown and invert
// active pressures, a simple approximation of the pressure averaged over
// the face height.
func (d Distribution) AverageActive() float64 {
	return 0.5 * (d.CrownActive + d.InvertActive)
}

// AveragePassive returns the trapezoidal mean of the crown and invert
// passive pressures.
func (d Distribution) AveragePassive() float64 {
	return 0.5 * (d.CrownPassive + d.InvertPassive)
}

// Drop returns how much the active pressure changes between the crown
// and the invert, in kPa. A positive drop means the pressure grows
// downward.
func (d Distribution) Drop() float64 {
	return d.InvertActive - d.CrownActive
}

// InterpolateActive evaluates the active pressure at an intermediate
// depth fraction f in [0, 1] between the crown (f=0) and the invert
// (f=1), assuming a linear distribution over the face height.
func (d Distribution) InterpolateActive(f float64) float64 {
	return d.CrownActive + f*(d.InvertActive-d.CrownActive)
}
