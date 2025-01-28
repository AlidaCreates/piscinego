package mypackage

func TrimAtoi(s string) int {
	var result int
	sign := 1
	foundDigit := false

	for i := 0; i < len(s); i++ {
		if s[i] == '-' {
			sign = -1
			foundDigit = true
			break
		} 
		if s[i] == '+' {
			foundDigit = true
			break
		}
		if s[i] >= '0' && s[i] <= '9' {
			foundDigit = true
			break
		}
	}

	for i := 0; i < len(s); i++ {
		if !foundDigit && !(s[i] >= '0' && s[i] <= '9') {
			continue
		}
		if s[i] >= '0' && s[i] <= '9' {
			result = result * 10 + int(s[i]-'0')
		} else {
			break
		}
	}
	return sign * result
}
