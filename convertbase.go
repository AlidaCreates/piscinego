package mypackage

func ConvertBase(nbr, baseFrom, baseTo string) string {
	nbrDeci := AtoiBase(nbr, baseFrom)
	nbrToBase := NbrToBase(nbrDeci, baseTo)
	return nbrToBase
}

func NbrToBase(nbr int, base string) string {
	l := 0
	neg := 1
	result := ""
	if len(base) < 2 {
		return ""
	}
	seen := make(map[rune]bool)
	baseArr := []rune(base)
	for _, r := range base {
		if r == '-' || r == '+' {
			return ""
		}
		if seen[r] {
			return ""
		}
		seen[r] = true
		l++
	}
	if nbr < 0 {
		neg *= -1
	}
	for nbr != 0 {
		result = string(baseArr[neg*(nbr%l)]) + result
		nbr /= l
	}
	return result
}
