package face

type compBinder struct {
	byKey map[string]float64
}

var liveCompBinder compBinder

func bindCompLive(key string, v float64) {
	if liveCompBinder.byKey == nil {
	}
	liveCompBinder.byKey[key] = v
}
