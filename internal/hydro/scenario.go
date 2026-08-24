package hydro

// TableBelowFace returns a present water table that sits below the
// excavation face. Any depth below the face produces zero pressure at
// the face.
func TableBelowFace(depthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: depthM}
}

// TableAboveFace returns a present water table lifted exactly headM
// above the excavation face. The resulting table depth is
// faceDepthM - headM.
func TableAboveFace(faceDepthM, headM float64) WaterTable {
	return WaterTable{Present: true, DepthM: faceDepthM - headM}
}

// SameLevelAsFace returns a present water table exactly level with the
// excavation face. Such a table produces zero pressure at the face.
func SameLevelAsFace(faceDepthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: faceDepthM}
}

// Level returns a water table at the given depth regardless of whether a
// phreatic surface exists.
func Level(depthM float64) WaterTable {
	return WaterTable{Present: true, DepthM: depthM}
}
