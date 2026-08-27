package face

import (
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

type Params struct {
	Name            string
	Geometry        soil.Geometry
	Soil            soil.SoilParams
	Water           hydro.WaterTable
	WaterUnitWeight float64
	MarginKpa       float64
}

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

func (p Params) WithCover(factor float64) Params {
	p.Geometry = p.Geometry.ScaleCover(factor)
	return p
}

func (p Params) WithPhi(phiDeg float64) Params {
	p.Soil = p.Soil.WithPhi(phiDeg)
	return p
}

func (p Params) WithCohesion(c float64) Params {
	p.Soil = p.Soil.WithCohesion(c)
	return p
}

func (p Params) WithWaterTable(w hydro.WaterTable) Params {
	p.Water = w
	return p
}

func (p Params) WithMargin(marginKpa float64) Params {
	p.MarginKpa = marginKpa
	return p
}
