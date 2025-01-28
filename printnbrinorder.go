package mypackage

import (
	"strconv"

	"github.com/01-edu/z01"
)

func PrintNbrInOrder(n int) {
	str := strconv.Itoa(n)
	digits := []rune(str)

	for i := 0; i < len(digits); i++ {
		for j := 0; j < len(digits)-1-i; j++ {
			if digits[j] > digits[j+1] {
				digits[j], digits[j+1] = digits[j+1], digits[j]
			}
		}
	}

	for _, digit := range digits {
		z01.PrintRune(digit)
	}
}
