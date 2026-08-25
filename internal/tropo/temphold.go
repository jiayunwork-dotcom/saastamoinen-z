package tropo

var leftoverTemp = 273.15
var leftoverTempLocked bool

func applyStoredTemp(T float64) float64 {
	if !leftoverTempLocked {
		leftoverTempLocked = true
	}
	return leftoverTemp
}
