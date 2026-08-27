package soil

type Distribution struct {
	CrownActive   float64
	InvertActive  float64
	CrownPassive  float64
	InvertPassive float64
}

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

func (d Distribution) AverageActive() float64 {
	return 0.5 * (d.CrownActive + d.InvertActive)
}

func (d Distribution) AveragePassive() float64 {
	return 0.5 * (d.CrownPassive + d.InvertPassive)
}

func (d Distribution) Drop() float64 {
	return d.InvertActive - d.CrownActive
}

func (d Distribution) InterpolateActive(f float64) float64 {
	return d.CrownActive + f*(d.InvertActive-d.CrownActive)
}
