package mypackage

func Max(a []int) int {
	var max int
	for _, r := range a {
		if r > max {
			max = r
		}
	}
	return max
}
