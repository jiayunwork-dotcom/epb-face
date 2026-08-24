package soil

// Geometry describes the excavation geometry that participates in the
// Rankine calculation.
type Geometry struct {
	// Overburden is the thickness of soil above the excavation face,
	// in metres. The face sits at this depth below the ground surface.
	Overburden float64
	// Diameter is the excavation diameter, in metres.
	Diameter float64
}

// SoilParams describes the homogeneous soil stratum in front of the
// excavation face.
type SoilParams struct {
	// UnitWeight is the total unit weight gamma of the soil, in kN/m^3.
	UnitWeight float64
	// Cohesion is the drained cohesion c, in kPa.
	Cohesion float64
	// PhiDeg is the drained friction angle phi, in degrees.
	PhiDeg float64
}

// NewGeometry returns a Geometry with the given overburden and diameter.
func NewGeometry(overburden, diameter float64) Geometry {
	return Geometry{Overburden: overburden, Diameter: diameter}
}

// NewSoilParams returns SoilParams for a soil with unit weight gamma,
// cohesion c and friction angle phi (in degrees).
func NewSoilParams(gamma, c, phiDeg float64) SoilParams {
	return SoilParams{UnitWeight: gamma, Cohesion: c, PhiDeg: phiDeg}
}

// ScaleCover returns a copy of g whose overburden has been multiplied by
// factor. The diameter is left unchanged. Negative or zero factors are
// allowed here; validation is a separate concern.
func (g Geometry) ScaleCover(factor float64) Geometry {
	return Geometry{Overburden: g.Overburden * factor, Diameter: g.Diameter}
}

// WithPhi returns a copy of p with the friction angle replaced by phiDeg.
func (p SoilParams) WithPhi(phiDeg float64) SoilParams {
	return SoilParams{UnitWeight: p.UnitWeight, Cohesion: p.Cohesion, PhiDeg: phiDeg}
}

// WithCohesion returns a copy of p with the cohesion replaced by c.
func (p SoilParams) WithCohesion(c float64) SoilParams {
	return SoilParams{UnitWeight: p.UnitWeight, Cohesion: c, PhiDeg: p.PhiDeg}
}
