package mypackage

func Compact(ptr *[]string) int {
	var gjfdlk []string

	for _, value := range *ptr {
		if value != "" {
			gjfdlk = append(gjfdlk, value)
		}
	}
	*ptr = gjfdlk
	return len(gjfdlk)
}
 