package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeCase(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "case.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write temp case: %v", err)
	}
	return path
}

func clayBody() string {
	return `{"name":"clay-12m","overburden_m":12,"diameter_m":6.2,` +
		`"unit_weight_kpa_per_m":18.5,"cohesion_kpa":20,"phi_deg":20,` +
		`"water_present":true,"water_table_depth_m":9,` +
		`"water_unit_weight_kpa_per_m":9.81,"margin_kpa":20}`
}

func TestPressureCommandPrintsFields(t *testing.T) {
	path := writeCase(t, clayBody())
	var buf bytes.Buffer
	if err := RunPressure([]string{path}, &buf); err != nil {
		t.Fatalf("RunPressure: %v", err)
	}
	for _, want := range []string{"Ka", "active sigma_a", "water u", "recommended range"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("output missing %q:\n%s", want, buf.String())
		}
	}
}

func TestPressureCommandJSONOutput(t *testing.T) {
	path := writeCase(t, clayBody())
	var buf bytes.Buffer
	if err := RunPressure([]string{"-json", path}, &buf); err != nil {
		t.Fatalf("RunPressure json: %v", err)
	}
	for _, want := range []string{"\"case\"", "\"ka\"", "\"lower_kpa\"", "\"upper_kpa\""} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("json output missing %q:\n%s", want, buf.String())
		}
	}
}

func TestPressureCommandRejectsZeroOverburden(t *testing.T) {
	path := writeCase(t, `{"overburden_m":0,"diameter_m":6.2,"unit_weight_kpa_per_m":18.5,"cohesion_kpa":20,"phi_deg":20}`)
	var buf bytes.Buffer
	if err := RunPressure([]string{path}, &buf); err == nil {
		t.Errorf("expected error for zero overburden")
	}
}

func TestPressureCommandRejectsUnknownField(t *testing.T) {
	path := writeCase(t, `{"overburden_m":12,"overburdenn":1}`)
	var buf bytes.Buffer
	if err := RunPressure([]string{path}, &buf); err == nil {
		t.Errorf("expected error for unknown JSON field")
	}
}

func TestPressureCommandMissingPath(t *testing.T) {
	var buf bytes.Buffer
	if err := RunPressure([]string{}, &buf); err == nil {
		t.Errorf("expected usage error when the path is missing")
	}
}

func TestDispatchUnknownSubcommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Dispatch([]string{"bogus"}, &out, &errBuf); code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
}

func TestDispatchPressureExitOK(t *testing.T) {
	path := writeCase(t, clayBody())
	var out, errBuf bytes.Buffer
	if code := Dispatch([]string{"pressure", path}, &out, &errBuf); code != ExitOK {
		t.Errorf("exit code = %d, want %d (stderr: %s)", code, ExitOK, errBuf.String())
	}
	if !strings.Contains(out.String(), "recommended range") {
		t.Errorf("pressure output missing range:\n%s", out.String())
	}
}
