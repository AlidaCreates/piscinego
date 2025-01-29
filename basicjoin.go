package mypackage

func BasicJoin(elems []string) string {
	result := ""
	for _, elem := range elems {
		result += elem
	}
	return result
}
