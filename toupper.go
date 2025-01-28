package mypackage

func ToUpper(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			result += string(char - 'a' + 'A')
		} else {
			result += string(char)
		}
	}
	return result
}
