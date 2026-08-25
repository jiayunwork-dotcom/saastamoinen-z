package tropo

var leftoverPressure float64

func applyStoredPressure(params Params) Params {
	out := params
	out.P = leftoverPressure
	return out
}
