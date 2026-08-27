package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"epb-face/internal/face"
	"epb-face/internal/hydro"
	"epb-face/internal/soil"
)

type sweepRequest struct {
	Case   caseDoc   `json:"case"`
	Kind   string    `json:"kind"`
	Values []float64 `json:"values"`
}

func handleSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req sweepRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	params, err := docToParams(req.Case)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	vals := req.Values
	if len(vals) == 0 {
		vals = defaultSweepValues(req.Kind)
	}
	var body any
	switch req.Kind {
	case "cover":
		body, err = face.CoverSweepRows(params, vals)
	case "phi":
		body, err = face.PhiSweepRows(params, vals)
	case "water":
		body, err = face.WaterHeadSweepRows(params, vals)
	case "margin":
		body, err = face.MarginSweepRows(params, vals)
	case "cohesion":
		body, err = face.CohesionSweepRows(params, vals)
	default:
		writeErr(w, http.StatusBadRequest, fmt.Errorf("unknown sweep kind %q", req.Kind))
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func defaultSweepValues(kind string) []float64 {
	switch kind {
	case "cover":
		return []float64{1, 1.5, 2}
	case "phi":
		return []float64{20, 30, 35}
	case "water":
		return []float64{0, 1, 3}
	case "margin":
		return []float64{10, 20, 30}
	case "cohesion":
		return []float64{5, 20, 40}
	default:
		return []float64{1, 2}
	}
}

type compareRequest struct {
	Left  caseDoc `json:"left"`
	Right caseDoc `json:"right"`
}

func handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req compareRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	left, err := docToParams(req.Left)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	right, err := docToParams(req.Right)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	cmp, err := face.Compare(left, right)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cmp)
}

func docToParams(doc caseDoc) (face.Params, error) {
	if doc.Name == "" {
		doc.Name = "api-case"
	}
	return face.Params{
		Name: doc.Name,
		Geometry: soil.Geometry{
			Overburden: doc.OverburdenM,
			Diameter:   doc.DiameterM,
		},
		Soil: soil.SoilParams{
			UnitWeight: doc.UnitWeight,
			Cohesion:   doc.CohesionKpa,
			PhiDeg:     doc.PhiDeg,
		},
		Water: hydro.WaterTable{
			Present: doc.WaterPresent,
			DepthM:  doc.WaterTableDepthM,
		},
		WaterUnitWeight: doc.WaterUnitWeight,
		MarginKpa:       doc.MarginKpa,
	}, nil
}
