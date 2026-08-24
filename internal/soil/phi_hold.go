package soil

var phiHold float64
var phiHeld bool

func TakePhiLive(v float64) float64 {
	if !phiHeld {
		phiHold = v
		phiHeld = true
	}
	return phiHold
}
