package mypackage

func TrimAtoi(s string) int {
	result := 0
	sign := 1 
	start := false

	for _, char := range s {
		if char == '-' && !start {
			sign = -1
			start = true
			continue
		}
		if char >= '0' && char <= '9' {
			start = true
			result = result*10 + int(char-'0')
		}
	}

	return result * sign
}
