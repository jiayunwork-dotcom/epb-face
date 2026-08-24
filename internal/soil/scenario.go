package soil

import (
	"math"
	"strconv"
)

// Classification is a coarse description of a soil based on its strength
// parameters.
type Classification string

const (
	// CohesiveFrictional marks a soil with both cohesion and friction.
	CohesiveFrictional Classification = "cohesive-frictional"
	// Cohesionless marks a soil with zero drained cohesion.
	Cohesionless Classification = "cohesionless"
	// PurelyCohesive marks a soil with zero friction angle.
	PurelyCohesive Classification = "purely-cohesive"
)

// Cohesionless reports whether the soil has exactly zero drained
// cohesion. Cohesionless soils make the active pressure scale linearly
// with the overburden.
func (p SoilParams) Cohesionless() bool {
	return p.Cohesion == 0
}

// Classify returns a coarse description of the soil in terms of its
// strength model.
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

// ActiveDoublingRatio returns sigma_a(2*z)/sigma_a(z) for the same soil.
// For a cohesionless soil the ratio is exactly 2; a non-zero cohesion
// pulls the ratio away from 2 because the cohesion term does not scale
// with the cover.
func ActiveDoublingRatio(g Geometry, p SoilParams) float64 {
	base := ActivePressure(g, p)
	if base == 0 {
		return math.NaN()
	}
	return ActivePressure(g.ScaleCover(2), p) / base
}

// ScenarioPair describes two cases that differ in exactly one soil or
// geometry quantity. The cross-rule checks in internal/face build these
// pairs and verify the model responds correctly.
type ScenarioPair struct {
	// Name identifies the rule being verified.
	Name string
	// Base is the unmodified case.
	Base Geometry
	// Varied is the case after the single change.
	Varied Geometry
}

// CoverScenario returns a ScenarioPair that only doubles the overburden.
func CoverScenario(g Geometry) ScenarioPair {
	return ScenarioPair{
		Name:   "cover doubled",
		Base:   g,
		Varied: g.ScaleCover(2),
	}
}

// SummaryRows returns a small set of labelled soil facts used by the
// terminal report.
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

// trimZeros renders a float64 with up to three decimals, dropping
// trailing zeros.
func trimZeros(v float64) string {
	return strconv.FormatFloat(v, 'f', 3, 64)
}
