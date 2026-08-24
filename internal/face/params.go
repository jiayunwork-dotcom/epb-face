package face

import (
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

// Params is the complete input of one support-pressure case.
type Params struct {
	// Name is a free-form label used in the report.
	Name string
	// Geometry carries the overburden and the excavation diameter.
	Geometry soil.Geometry
	// Soil carries the soil unit weight, cohesion and friction angle.
	Soil soil.SoilParams
	// Water describes the phreatic surface, if any.
	Water hydro.WaterTable
	// WaterUnitWeight is gamma_w in kN/m^3. It is only consulted when
	// the table is present and above the face.
	WaterUnitWeight float64
	// MarginKpa is the safety margin (预留) added to both bounds of
	// the recommended range, in kPa.
	MarginKpa float64
}

// NewParams builds a Params value from its parts.
func NewParams(
	name string,
	geom soil.Geometry,
	s soil.SoilParams,
	w hydro.WaterTable,
	gammaW, marginKpa float64,
) Params {
	return Params{
		Name:            name,
		Geometry:        geom,
		Soil:            s,
		Water:           w,
		WaterUnitWeight: gammaW,
		MarginKpa:       marginKpa,
	}
}

// WithCover returns a copy of p whose overburden is scaled by factor.
// All other inputs are unchanged.
func (p Params) WithCover(factor float64) Params {
	p.Geometry = p.Geometry.ScaleCover(factor)
	return p
}

// WithPhi returns a copy of p with a new friction angle.
func (p Params) WithPhi(phiDeg float64) Params {
	p.Soil = p.Soil.WithPhi(phiDeg)
	return p
}

// WithCohesion returns a copy of p with a new cohesion.
func (p Params) WithCohesion(c float64) Params {
	p.Soil = p.Soil.WithCohesion(c)
	return p
}

// WithWaterTable returns a copy of p with a new water table.
func (p Params) WithWaterTable(w hydro.WaterTable) Params {
	p.Water = w
	return p
}

// WithMargin returns a copy of p with a new safety margin.
func (p Params) WithMargin(marginKpa float64) Params {
	p.MarginKpa = marginKpa
	return p
}
