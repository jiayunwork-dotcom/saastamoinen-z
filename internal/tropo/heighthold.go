package tropo

var leftoverHeightSet bool
var leftoverHeight float64

func applyStoredHeight(Hkm float64) float64 {
	if !leftoverHeightSet {
		leftoverHeight = 0
		leftoverHeightSet = true
	}
	return leftoverHeight
}
