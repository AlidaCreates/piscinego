package mypackage

import "github.com/01-edu/z01"

func IterativeFactorial(nb int) int {
	// If the number is negative or exceeds 20 (to avoid overflow), return 0
	if nb < 0 || nb > 20 {
		return 0
	}

	// Base case: factorial of 0 is 1
	if nb == 0 {
		return 1
	}

	// Start with 1, then multiply iteratively
	result := 1
	for i := 1; i <= nb; i++ {
		result *= i
	}

	return result
}
