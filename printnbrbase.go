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
	
	if nbr == -9223372036854775808 {
		z01.PrintRune('-')
		z01.PrintRune(rune(base[2]))  // Print the first digit for this special case
		nbr = 9223372036854775807      // Use the maximum positive value to print the rest
	}

	if nbr < 0 {
		z01.PrintRune('-')
	}

	num := nbr
	if nbr < 0 {
		num = -num
	}

	var result []rune
	baseLen := len(base)

	for num > 0 {
		result = append([]rune{rune(base[num%baseLen])}, result...)
		num /= baseLen
	}

	for _, r := range result {
		z01.PrintRune(r)
	}
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			return false
		}
		seen[r] = true
	}

	return true
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}
