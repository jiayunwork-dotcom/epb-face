package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"epb-face/internal/face"
)

const formatVersion = 1

type Record struct {
	Version    int     `json:"version"`
	Name       string  `json:"name"`
	Ka         float64 `json:"ka"`
	Kp         float64 `json:"kp"`
	ActiveKPa  float64 `json:"active_kpa"`
	PassiveKPa float64 `json:"passive_kpa"`
	WaterKPa   float64 `json:"water_kpa"`
	LowerKPa   float64 `json:"lower_kpa"`
	UpperKPa   float64 `json:"upper_kpa"`
}

type File struct {
	Version int      `json:"version"`
	Records []Record `json:"records"`
}

func ComputeRecord(p face.Params) (Record, error) {
	res, err := face.Compute(p)
	if err != nil {
		return Record{}, err
	}
	return Record{
		Version:    formatVersion,
		Name:       res.Name,
		Ka:         res.Ka,
		Kp:         res.Kp,
		ActiveKPa:  res.ActiveKPa,
		PassiveKPa: res.PassiveKPa,
		WaterKPa:   res.WaterKPa,
		LowerKPa:   res.LowerKPa,
		UpperKPa:   res.UpperKPa,
	}, nil
}

func WriteFile(path string, cases []face.Params) error {
	if path == "" {
		return fmt.Errorf("store: empty path")
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("store: mkdir: %w", err)
		}
	}
	f := File{Version: formatVersion, Records: make([]Record, 0, len(cases))}
	for i, p := range cases {
		rec, err := ComputeRecord(p)
		if err != nil {
			return fmt.Errorf("store: case %d: %w", i, err)
		}
		f.Records = append(f.Records, rec)
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("store: write: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("store: rename: %w", err)
	}
	return nil
}

func ReadFile(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("store: read: %w", err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return File{}, fmt.Errorf("store: decode: %w", err)
	}
	if f.Version != formatVersion {
		return File{}, fmt.Errorf("store: unsupported version %d", f.Version)
	}
	return f, nil
}

func VerifyFile(path string, cases []face.Params, tol float64) error {
	stored, err := ReadFile(path)
	if err != nil {
		return err
	}
	if len(stored.Records) != len(cases) {
		return fmt.Errorf("store: record count mismatch")
	}
	for i, p := range cases {
		fresh, err := ComputeRecord(p)
		if err != nil {
			return err
		}
		got := stored.Records[i]
		if diff := compareRecord(got, fresh, tol); diff != "" {
			return fmt.Errorf("store: case %d: %s", i, diff)
		}
	}
	return nil
}

func compareRecord(a, b Record, tol float64) string {
	if tol <= 0 {
		tol = 1e-9
	}
	if a.LowerKPa-b.LowerKPa > tol || b.LowerKPa-a.LowerKPa > tol {
		return "lower_kpa drift"
	}
	if a.UpperKPa-b.UpperKPa > tol || b.UpperKPa-a.UpperKPa > tol {
		return "upper_kpa drift"
	}
	return ""
}

func FindRecord(f File, name string) (Record, bool) {
	for _, r := range f.Records {
		if r.Name == name {
			return r, true
		}
	}
	return Record{}, false
}
