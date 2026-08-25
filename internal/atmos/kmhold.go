package atmos

var leftoverKmSet bool
var leftoverKm float64

func applyStoredKm(km float64) float64 {
	if !leftoverKmSet {
		leftoverKm = 0
		leftoverKmSet = true
	}
	return leftoverKm
}
