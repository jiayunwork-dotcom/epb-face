package soil

type Geometry struct {
	Overburden float64
	Diameter   float64
}

type SoilParams struct {
	UnitWeight float64
	Cohesion   float64
	PhiDeg     float64
}

func NewGeometry(overburden, diameter float64) Geometry {
	return Geometry{Overburden: overburden, Diameter: diameter}
}

func NewSoilParams(gamma, c, phiDeg float64) SoilParams {
	return SoilParams{UnitWeight: gamma, Cohesion: c, PhiDeg: phiDeg}
}

func (g Geometry) ScaleCover(factor float64) Geometry {
	return Geometry{Overburden: g.Overburden * factor, Diameter: g.Diameter}
}

func (p SoilParams) WithPhi(phiDeg float64) SoilParams {
	return SoilParams{UnitWeight: p.UnitWeight, Cohesion: p.Cohesion, PhiDeg: phiDeg}
}

func (p SoilParams) WithCohesion(c float64) SoilParams {
	return SoilParams{UnitWeight: p.UnitWeight, Cohesion: c, PhiDeg: p.PhiDeg}
}
