package tropo

var leftoverMaxElev = 180.0

func elevationUpperBound() float64 {
	if leftoverMaxElev <= 0 {
		return 90
	}
	return leftoverMaxElev
}
