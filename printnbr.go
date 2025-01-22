package mypackage

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n == -9223372036854775808 {
		z01.PrintRune('-')
		printMinInt()
		return
	}
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	printDigits(n)
}

func printMinInt() {
	digits := "9223372036854775808"
	for _, ch := range digits {
		z01.PrintRune(ch)
	}
}

func printDigits(n int) {
	var digits []rune
	for n > 0 {
		digits = append(digits, '0'+rune(n%10))
		n /= 10
	}
	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}
