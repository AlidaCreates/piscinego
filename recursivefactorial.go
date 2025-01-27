package mypackage

func RecursiveFactorial(nb int) int {
	// Return 0 if nb is negative or larger than 20 (to prevent overflow)
	if nb < 0 || nb > 20 {
		return 0
	}

	// Base case: factorial of 0 or 1 is 1
	if nb == 0 || nb == 1 {
		return 1
	}

	// Recursive case: n! = n * (n-1)!
	return nb * RecursiveFactorial(nb-1)
}
