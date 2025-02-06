package mypackage

func IsSorted(f func(a, b int) int, a []int) bool {
	isAscending := true
	isDescending := true
	for i := 0; i < len(a) - 1; i++ {
		res := f(a[i], a[i+1])
		if res > 0 {
			isDescending = false
		} else if res < 0 {
			isAscending = false
		}
	}
	return isAscending || isDescending
}
