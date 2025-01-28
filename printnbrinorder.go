package mypackage

import (
	"github.com/01-edu/z01"
)

func PrintNbrInOrder(n int) {
	// Step 1: Handle edge case for n = 0
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	// Step 2: Extract digits from n
	var digits []rune
	for n > 0 {
		digit := n % 10        // Get the last digit
		digits = append(digits, rune(digit+'0')) // Convert to rune and append to the slice
		n = n / 10             // Remove the last digit from n
	}
	// Step 3: Sort the digits manually (Bubble sort)
	for i := 0; i < len(digits); i++ {
		for j := 0; j < len(digits)-1-i; j++ {
			if digits[j] > digits[j+1] {
				// Swap the digits
				digits[j], digits[j+1] = digits[j+1], digits[j]
			}
		}
	}
	// Step 4: Print the sorted digits
	for _, digit := range digits {
		z01.PrintRune(digit)
	}
}
