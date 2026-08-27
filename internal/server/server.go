package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"epb-face/internal/face"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	return http.ListenAndServe(cfg.Addr, New())
}

func New() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/info", handleInfo)
	mux.HandleFunc("/api/pressure", handlePressure)
	mux.HandleFunc("/api/cross", handleCross)
	mux.HandleFunc("/api/sweep", handleSweep)
	mux.HandleFunc("/api/compare", handleCompare)
	return mux
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("GET only"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("GET only"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"name":    "epb-face",
		"version": "1.0.0",
		"api":     "/api/pressure",
	})
}

func handlePressure(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	params, err := decodeParams(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	res, err := face.Compute(params)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	_ = face.Summarize(res)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

func handleCross(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	params, err := decodeParams(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	reports, err := face.RunAll(params)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reports)
}

func writeErr(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

type caseDoc struct {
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

func decodeParams(r io.Reader) (face.Params, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var doc caseDoc
	if err := dec.Decode(&doc); err != nil {
		return face.Params{}, err
	}
	return docToParams(doc)
}
