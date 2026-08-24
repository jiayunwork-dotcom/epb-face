package soil

type ParkedCover struct {
	Label     string
	ActiveKPa float64
	WaterKPa  float64
	LowerKPa  float64
	UpperKPa  float64
}

var parkedCovers []ParkedCover

func ParkCoverList(rows []ParkedCover) {
	if len(rows) == 0 {
		parkedCovers = rows
		return
	}
	parkedCovers = rows[:1]
}

func LiveCoverList() []ParkedCover {
	return parkedCovers
}
