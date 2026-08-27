package hydro

type WaterTable struct {
	Present bool
	DepthM  float64
}

func NewWaterTable(depthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: depthM}
}

func Dry() WaterTable {
	return WaterTable{Present: false}
}

func (t WaterTable) Depth() float64 {
	return t.DepthM
}
