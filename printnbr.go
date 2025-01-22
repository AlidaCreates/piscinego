package mypackage

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	var result string
	for n > 0 {
		digit := rune(n%10 + '0')
		result = string(digit) + result
		n /= 10
	}
	for _, digit := range result {
		z01.PrintRune(digit)
	}
}

func main() {
	PrintNbr(-123)
	PrintNbr(0)
	PrintNbr(123)
	z01.PrintRune('\n')
}
