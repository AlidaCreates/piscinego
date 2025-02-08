package mypackage

func StringToIntSlice(str string) []int {
	var jde []int
	for _, value := range str {
		jde = append(jde, int(value))
	}
	return jde
}
