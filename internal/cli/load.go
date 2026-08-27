package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"epb-face/internal/face"
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

type inputDoc struct {
	Name             string  `json:"name"`
	OverburdenM      float64 `json:"overburden_m"`
	DiameterM        float64 `json:"diameter_m"`
	UnitWeight       float64 `json:"unit_weight_kpa_per_m"`
	CohesionKpa      float64 `json:"cohesion_kpa"`
	PhiDeg           float64 `json:"phi_deg"`
	WaterPresent     bool    `json:"water_present"`
	WaterTableDepthM float64 `json:"water_table_depth_m"`
	WaterUnitWeight  float64 `json:"water_unit_weight_kpa_per_m"`
	MarginKpa        float64 `json:"margin_kpa"`
}

func LoadParams(path string) (face.Params, error) {
	f, err := os.Open(path)
	if err != nil {
		return face.Params{}, fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var doc inputDoc
	if err := dec.Decode(&doc); err != nil {
		return face.Params{}, fmt.Errorf("%s: invalid case document: %w", path, err)
	}
	if err := ensureEOF(dec); err != nil {
		return face.Params{}, fmt.Errorf("%s: invalid case document: %w", path, err)
	}

	if doc.Name == "" {
		doc.Name = path
	}
	return doc.toParams(), nil
}

func (d inputDoc) toParams() face.Params {
	return face.Params{
		Name: d.Name,
		Geometry: soil.Geometry{
			Overburden: d.OverburdenM,
			Diameter:   d.DiameterM,
		},
		Soil: soil.SoilParams{
			UnitWeight: d.UnitWeight,
			Cohesion:   d.CohesionKpa,
			PhiDeg:     d.PhiDeg,
		},
		Water: hydro.WaterTable{
			Present: d.WaterPresent,
			DepthM:  d.WaterTableDepthM,
		},
		WaterUnitWeight: d.WaterUnitWeight,
		MarginKpa:       d.MarginKpa,
	}
}

func ensureEOF(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("trailing content after the document")
		}
		return err
	}
	return nil
}
