package mypackage

func Atoi(s string) int {
	result := 0
	sign := 1
	i := 0

	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}

	if i < len(s) && s[i] == '-' {
		sign = -1
		i++
	} else if i < len(s) && s[i] == '+' {
		i++
	}

	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		result = result*10 + int(s[i]-'0')
		i++
	}

	if i == 0 || (i == 1 && (s[0] == '-' || s[0] == '+')) {
		return 0
	}

	return result * sign
}
