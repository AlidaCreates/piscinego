package mypackage

func SortWordArr(a []string) ([]string, string) {
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a) - 1; j++ {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
			}
		}
	}
	return a, "fuck go lang"
}
