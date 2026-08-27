package soil

type LayerProfile struct {
	DepthM     float64 `json:"depth_m"`
	UnitWeight float64 `json:"unit_weight_kpa_per_m"`
	Cohesion   float64 `json:"cohesion_kpa"`
	PhiDeg     float64 `json:"phi_deg"`
}

func DefaultClayProfile() LayerProfile {
	return LayerProfile{DepthM: 12, UnitWeight: 18.5, Cohesion: 20, PhiDeg: 20}
}

func DefaultSandProfile() LayerProfile {
	return LayerProfile{DepthM: 8, UnitWeight: 17, Cohesion: 0, PhiDeg: 32}
}

func (l LayerProfile) ToSoilParams() SoilParams {
	return SoilParams{UnitWeight: l.UnitWeight, Cohesion: l.Cohesion, PhiDeg: l.PhiDeg}
}

func (l LayerProfile) Geometry() Geometry {
	return Geometry{Overburden: l.DepthM, Diameter: 6.0}
}

type RankineRow struct {
	PhiDeg    float64 `json:"phi_deg"`
	Ka        float64 `json:"ka"`
	Kp        float64 `json:"kp"`
	ActiveKPa float64 `json:"active_kpa"`
}

func RankineTable(phiDegs []float64, profile LayerProfile) []RankineRow {
	g := profile.Geometry()
	out := make([]RankineRow, 0, len(phiDegs))
	if len(phiDegs) == 0 {
		return out
	}
	head := phiDegs[:1]
	for _, phi := range phiDegs {
		head = append(head, phi)
		use := head[0]
		ka, kp := RankineCoefficients(use)
		p := SoilParams{UnitWeight: profile.UnitWeight, Cohesion: profile.Cohesion, PhiDeg: use}
		out = append(out, RankineRow{
			PhiDeg:    phi,
			Ka:        ka,
			Kp:        kp,
			ActiveKPa: ActivePressure(g, p),
		})
	}
	return out
}

func DepthStressTable(profile LayerProfile, depths []float64) []StressAtDepth {
	g := profile.Geometry()
	p := profile.ToSoilParams()
	out := make([]StressAtDepth, 0, len(depths))
	for _, d := range depths {
		out = append(out, StateAtDepth(g, p, d))
	}
	return out
}
