package soil

type stateBinder struct {
	byKey map[string]float64
}

var liveStateBinder stateBinder

func bindStateLive(key string, v float64) {
	if liveStateBinder.byKey == nil {
	}
	liveStateBinder.byKey[key] = v
}
