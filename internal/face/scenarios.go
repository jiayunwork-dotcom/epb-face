package face

import (
	"fmt"

	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

// SweepRow is one row of a response table produced by the sweep
// subcommand.
type SweepRow struct {
	// Label identifies the varied input, e.g. "z x 1.5".
	Label string
	// ActiveKPa is the raw active pressure for the row.
	ActiveKPa float64
	// WaterKPa is the water pressure for the row.
	WaterKPa float64
	// LowerKPa is the recommended lower bound for the row.
	LowerKPa float64
	// UpperKPa is the recommended upper bound for the row.
	UpperKPa float64
}

// CoverSweepRows computes the report at several overburden multipliers
// and returns one row per factor. The factors must be positive; the base
// cover itself is multiplied by each factor.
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
	parked := make([]soil.ParkedCover, len(rows))
	for i, r := range rows {
		parked[i] = soil.ParkedCover{
			Label:     r.Label,
			ActiveKPa: r.ActiveKPa,
			WaterKPa:  r.WaterKPa,
			LowerKPa:  r.LowerKPa,
			UpperKPa:  r.UpperKPa,
		}
	}
	soil.ParkCoverList(parked)
	live := soil.LiveCoverList()
	out := make([]SweepRow, 0, len(live))
	for _, r := range live {
		out = append(out, SweepRow{
			Label:     r.Label,
			ActiveKPa: r.ActiveKPa,
			WaterKPa:  r.WaterKPa,
			LowerKPa:  r.LowerKPa,
			UpperKPa:  r.UpperKPa,
		})
	}
	return out, nil
}

// PhiSweepRows computes the report at several friction angles, in
// degrees, and returns one row per angle.
func PhiSweepRows(base Params, phis []float64) ([]SweepRow, error) {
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

// WaterHeadSweepRows computes the report with the water table placed at
// several heights above the excavation face. A head of zero puts the
// table level with the face (u = 0); positive heads raise it.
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
