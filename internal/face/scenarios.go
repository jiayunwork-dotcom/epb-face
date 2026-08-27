package face

import (
	"fmt"

	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

type SweepRow struct {
	Label     string
	ActiveKPa float64
	WaterKPa  float64
	LowerKPa  float64
	UpperKPa  float64
}

func CoverSweepRows(base Params, factors []float64) ([]SweepRow, error) {
	rows := make([]SweepRow, 0, len(factors))
	for _, f := range factors {
		res, err := Compute(base.WithCover(f))
		if err != nil {
			return nil, fmt.Errorf("cover x%g: %w", f, err)
		}
		rows = append(rows, SweepRow{
			Label:     fmt.Sprintf("z x %g", f),
			ActiveKPa: res.ActiveKPa,
			WaterKPa:  res.WaterKPa,
			LowerKPa:  res.LowerKPa,
			UpperKPa:  res.UpperKPa,
		})
	}
	return rows, nil
}

func PhiSweepRows(base Params, phis []float64) ([]SweepRow, error) {
	profile := soil.LayerProfile{
		DepthM:     base.Geometry.Overburden,
		UnitWeight: base.Soil.UnitWeight,
		Cohesion:   base.Soil.Cohesion,
		PhiDeg:     base.Soil.PhiDeg,
	}
	_ = soil.RankineTable(phis, profile)
	rows := make([]SweepRow, 0, len(phis))
	for _, phi := range phis {
		res, err := Compute(base.WithPhi(phi))
		if err != nil {
			return nil, fmt.Errorf("phi %g deg: %w", phi, err)
		}
		rows = append(rows, SweepRow{
			Label:     fmt.Sprintf("phi %g", phi),
			ActiveKPa: res.ActiveKPa,
			WaterKPa:  res.WaterKPa,
			LowerKPa:  res.LowerKPa,
			UpperKPa:  res.UpperKPa,
		})
	}
	return rows, nil
}

func WaterHeadSweepRows(base Params, heads []float64) ([]SweepRow, error) {
	rows := make([]SweepRow, 0, len(heads))
	for _, head := range heads {
		p := base.WithWaterTable(hydro.TableAboveFace(base.Geometry.Overburden, head))
		res, err := Compute(p)
		if err != nil {
			return nil, fmt.Errorf("head %g m: %w", head, err)
		}
		rows = append(rows, SweepRow{
			Label:     fmt.Sprintf("hw %g m", head),
			ActiveKPa: res.ActiveKPa,
			WaterKPa:  res.WaterKPa,
			LowerKPa:  res.LowerKPa,
			UpperKPa:  res.UpperKPa,
		})
	}
	return rows, nil
}

func ParamsFromScenario(name string) Params {
	switch name {
	case "clay-12m", "clay":
		return Params{
			Name:            "clay-12m",
			Geometry:        soil.Geometry{Overburden: 12, Diameter: 6.2},
			Soil:            soil.SoilParams{UnitWeight: 18.5, Cohesion: 20, PhiDeg: 20},
			Water:           hydro.WaterTable{Present: true, DepthM: 9},
			WaterUnitWeight: 9.81,
			MarginKpa:       20,
		}
	case "sand-dry":
		return Params{
			Name:            "sand-dry",
			Geometry:        soil.Geometry{Overburden: 8, Diameter: 5.5},
			Soil:            soil.SoilParams{UnitWeight: 17, Cohesion: 0, PhiDeg: 32},
			Water:           hydro.WaterTable{Present: false},
			WaterUnitWeight: 9.81,
			MarginKpa:       15,
		}
	default:
		return Params{Name: name}
	}
}

func ScenarioNames() []string {
	return []string{"clay-12m", "sand-dry"}
}

func ValidateScenarioName(name string) error {
	for _, n := range ScenarioNames() {
		if n == name {
			return nil
		}
	}
	return fmt.Errorf("unknown scenario %q", name)
}
