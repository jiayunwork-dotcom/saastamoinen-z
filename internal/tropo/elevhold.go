package tropo

var leftoverElev = 30.0
var leftoverElevLocked bool

func applyStoredElevation(elevDeg float64) float64 {
	if !leftoverElevLocked {
		leftoverElevLocked = true
	}
	return leftoverElev
}
