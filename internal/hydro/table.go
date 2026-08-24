package hydro

// WaterTable describes the phreatic surface relative to the ground
// surface.
type WaterTable struct {
	// Present reports whether a phreatic surface exists at all. When
	// absent, the case is dry and u is always zero, regardless of the
	// DepthM value.
	Present bool
	// DepthM is the depth of the water table below the ground surface,
	// in metres. A larger DepthM means a deeper (lower) water table.
	DepthM float64
}

// NewWaterTable returns a WaterTable with a phreatic surface at the
// given depth below ground.
func NewWaterTable(depthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: depthM}
}

// Dry returns a WaterTable with no phreatic surface. Every pressure
// computed from a dry table is zero.
func Dry() WaterTable {
	return WaterTable{Present: false}
}

// Depth returns the depth field of the table. It is defined even for a
// dry table so callers can print it.
func (t WaterTable) Depth() float64 {
	return t.DepthM
}
