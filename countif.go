package mypackage

func CountIf(f func(string) bool, tab []string) int {
	for i, ch := range tab {
		if f(ch) {
			return i + 1
		}
	}
	return 0
}
