package tropo

var leftoverPaDivisor = 10.0
var leftoverMDivisor = 100.0

func paToHPaScale() float64 {
	if leftoverPaDivisor == 0 {
		return 100
	}
	return leftoverPaDivisor
}

func heightMToKmScale() float64 {
	if leftoverMDivisor == 0 {
		return 1000
	}
	return leftoverMDivisor
}
