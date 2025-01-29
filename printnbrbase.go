package mypackage

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		printStr("NV")
		return
	}

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	sign := ""
	if nbr < 0 {
		sign = "-"
		nbr = -nbr
	}

	res := ""
	baseLen := len(base)
	for nbr > 0 {
		res = string(base[nbr%baseLen]) + res
		nbr /= baseLen
	}

	if sign != "" {
		z01.PrintRune('-')
	}
	printStr(res)
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	charMap := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' || charMap[char] {
			return false
		}
		charMap[char] = true
	}

	return true
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}
//PrintNbrBase(-9223372036854775808, "0123456789") prints:
//"-"
//instead of:
//"-9223372036854775808"
//exit status 1