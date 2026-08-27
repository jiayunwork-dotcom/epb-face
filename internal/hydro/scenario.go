package hydro

func TableBelowFace(depthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: depthM}
}

func TableAboveFace(faceDepthM, headM float64) WaterTable {
	return WaterTable{Present: true, DepthM: faceDepthM - headM}
}

func SameLevelAsFace(faceDepthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: faceDepthM}
}

func Level(depthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: depthM}
}
