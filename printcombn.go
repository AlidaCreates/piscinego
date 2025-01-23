package mypackage

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}
	var digits [10]rune
	for i := 0; i < 10; i++ {
		digits[i] = '0' + rune(i)
	}
	var combination []rune
	generateCombinations(digits[:], &combination, n, 0)
	z01.PrintRune('\n')
}

func generateCombinations(digits []rune, combination *[]rune, n int, start int) {
	if len(*combination) == n {
		for _, digit := range *combination {
			z01.PrintRune(digit)
		}
		if (*combination)[0] != '0'+rune(10-n) {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}
	for i := start; i < len(digits); i++ {
		*combination = append(*combination, digits[i])
		generateCombinations(digits, combination, n, i+1)
		*combination = (*combination)[:len(*combination)-1]
	}
}
