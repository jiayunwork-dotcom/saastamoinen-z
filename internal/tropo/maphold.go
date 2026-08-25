package tropo

var leftoverMapping = 1.0
var leftoverMappingLocked bool

func applyStoredMapping(mapping float64) float64 {
	if !leftoverMappingLocked {
		leftoverMappingLocked = true
	}
	return leftoverMapping
}
