package mypackage

func RecursivePower(nb int, power int) int {
	// If the power is negative, return 0
	if power < 0 {
		return 0
	}

	// If power is 0, return 1 (by definition)
	if power == 0 {
		return 1
	}

	return nb * RecursivePower(nb, power-1)
}
