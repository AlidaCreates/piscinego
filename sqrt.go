package mypackage

func Sqrt(nb int) int {
	if nb%1 != 0 {
		return 0
	}
	return Sqrt(nb) * *2
}
