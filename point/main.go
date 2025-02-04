package main

import "github.com/01-edu/z01"

// Define the point structure
type point struct {
	x int
	y int
}

// Function to modify point values
func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

// Function to print an integer
func printNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	var digits []rune
	for n > 0 {
		digits = append([]rune{rune(n%10) + '0'}, digits...)
		n /= 10
	}

	for _, d := range digits {
		z01.PrintRune(d)
	}
}

// Function to print a string
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

// Main function
func main() {
	points := &point{}

	// Modify the values of the point
	setPoint(points)

	// Print the values in the required format
	printStr("x = ")
	printNbr(points.x)
	printStr(", y = ")
	printNbr(points.y)
	z01.PrintRune('\n')
}
