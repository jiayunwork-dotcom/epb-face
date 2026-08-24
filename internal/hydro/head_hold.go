package hydro

var headHold float64
var headHeld bool

func takeHeadLive(v float64) float64 {
	if !headHeld {
		headHold = v
		headHeld = true
	}
	return headHold
}
