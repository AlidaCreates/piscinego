package mypackage

func ConvertBase(nbr, baseFrom, baseTo string) string {
	dec := atoiBase(nbr, baseFrom)
	return nbrBase(dec, baseTo)
}

func nbrBase(nbr int, base string) string {
	if len(base) < 2 {
		return ""
	}
	seen := make(map[rune]bool)
	baseArr := []rune(base)
	d := 0
	for _, r := range baseArr {
		if r == '-' || r == '+' {
			return ""
		}
		if seen[r] {
			return ""
		}
		seen[r] = true
		d++
	}
	result := ""
	neg := 1
	if nbr < 0 {
		neg = -neg
		result += "-"
	}
	for nbr != 0 {
		result = string(baseArr[neg*(nbr%d)]) + result
		nbr /= d
	}
	return result
}

func atoiBase(s string, base string) int {
	if len(base) < 2 {
		return 0
	}
	seen := make(map[rune]bool)
	baseArr := []rune(base)
	d := 0
	hash := make(map[rune]int)
	for i, r := range baseArr {
		if r == '-' || r == '+' {
			return 0
		}
		if seen[r] {
			return 0
		}
		hash[r] = i
		seen[r] = true
		d++
	}
	result := 0
	sp := 0
	for i := len(s) - 1; i > -1; i-- {
		result += hash[rune(s[i])] * pow(d, sp)
		sp++
	}
	return result
}

func pow(a, b int) int {
	result := 1
	for i := 0; i < b; i++ {
		result *= a
	}
	return result
}
