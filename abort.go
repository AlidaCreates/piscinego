package mypackage

func Abort(a, b, c, d, e int) int {
	args := []int{a, b, c, d, e}
	for i := 0; i < 4; i++ {
		for j := 0; j < 4-i; j++ {
			if args[j] > args[j+1] {
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}
	return args[2]
}
