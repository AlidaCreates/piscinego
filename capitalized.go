package mypackage

func Capitalize(s string) string {
	result := []rune(s)
	for i := 0; i < len(result); i++ {
		if i == 0 || !isAlphanumeric(result[i-1]) {
			// Capitalize the first letter of the word
			if result[i] >= 'a' && result[i] <= 'z' {
				result[i] -= 32
			}
		} else {
			// Lowercase the rest of the letters
			if result[i] >= 'A' && result[i] <= 'Z' {
				result[i] += 32
			}
		}
	}
	return string(result)
}

func isAlphanumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}
