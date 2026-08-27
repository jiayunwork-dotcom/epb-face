package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d", rr.Code)
	}
}

func TestPressureEndpoint(t *testing.T) {
	mux := New()
	payload := `{"name":"clay","overburden_m":12,"diameter_m":6.2,"unit_weight_kpa_per_m":18.5,"cohesion_kpa":20,"phi_deg":20,"water_present":true,"water_table_depth_m":9,"water_unit_weight_kpa_per_m":9.81,"margin_kpa":20}`
	req := httptest.NewRequest(http.MethodPost, "/api/pressure", strings.NewReader(payload))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var out map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["lower_kpa"] == nil {
		t.Fatalf("%v", out)
	}
}

func TestCrossEndpoint(t *testing.T) {
	mux := New()
	payload := `{"overburden_m":12,"diameter_m":6.2,"unit_weight_kpa_per_m":18.5,"cohesion_kpa":20,"phi_deg":20,"water_present":true,"water_table_depth_m":9,"water_unit_weight_kpa_per_m":9.81,"margin_kpa":20}`
	req := httptest.NewRequest(http.MethodPost, "/api/cross", strings.NewReader(payload))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}
