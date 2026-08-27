package soil

import (
	"math"
	"strconv"
)

type Classification string

const (
	CohesiveFrictional Classification = "cohesive-frictional"
	Cohesionless       Classification = "cohesionless"
	PurelyCohesive     Classification = "purely-cohesive"
)

func (p SoilParams) Cohesionless() bool {
	return p.Cohesion == 0
}

func (p SoilParams) Classify() Classification {
	switch {
	case p.Cohesion == 0:
		return Cohesionless
	case p.PhiDeg == 0:
		return PurelyCohesive
	default:
		return CohesiveFrictional
	}
}

func ActiveDoublingRatio(g Geometry, p SoilParams) float64 {
	base := ActivePressure(g, p)
	if base == 0 {
		return math.NaN()
	}
	return ActivePressure(g.ScaleCover(2), p) / base
}

type ScenarioPair struct {
	Name   string
	Base   Geometry
	Varied Geometry
}

func CoverScenario(g Geometry) ScenarioPair {
	return ScenarioPair{
		Name:   "cover doubled",
		Base:   g,
		Varied: g.ScaleCover(2),
	}
}

func SummaryRows(g Geometry, p SoilParams) []string {
	rows := []string{
		"overburden: " + formatM(g.Overburden),
		"diameter:   " + formatM(g.Diameter),
		"face ratio: " + formatRatio(FaceRatio(g)),
		"phi:        " + formatDeg(p.PhiDeg),
		"soil:       " + string(p.Classify()),
	}
	return rows
}

func formatM(v float64) string {
	return trimZeros(v) + " m"
}

func formatDeg(v float64) string {
	return trimZeros(v) + " deg"
}

func formatRatio(v float64) string {
	if math.IsInf(v, 1) {
		return "inf"
	}
	return trimZeros(v)
}

func trimZeros(v float64) string {
	return strconv.FormatFloat(v, 'f', 3, 64)
}
