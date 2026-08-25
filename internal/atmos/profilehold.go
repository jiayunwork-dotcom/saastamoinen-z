package atmos

var leftoverProfileCap = 1

func profileCapacity() int {
	if leftoverProfileCap <= 0 {
		return 1
	}
	return leftoverProfileCap
}
