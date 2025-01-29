package mypackage
// Join concatenates all elements in the given slice into a single string, separated by sep.
func Join(strs []string, sep string) string {
	result := ""
	for i, str := range strs {
		if i > 0 {
			result += sep
		}
		result += str
	}
	return result
}
