package piscine

import "github.com/01-edu/z01"

func main() {
	QuadB(5, 3)
}

func QuadB(x, y int) {
	if x != 0 && y != 0 {
		// Print the first horizontal line with corner '/' and '\'
		PrintHorizontal(x, '/', '\\', '*')

		// If y > 1, print vertical sides
		if y > 1 {
			// Print the middle part (vertical sides) of the shape
			for i := 1; i < y-1; i++ {
				PrintHorizontal(x, '*', '*', ' ')
			}

			// Print the last horizontal line with corner '\' and '/'
			PrintHorizontal(x, '\\', '/', '*')
		}
	}
}

func PrintHorizontal(x int, cornerFirst, cornerSecond, midle rune) {
	// Iterate over each position of the horizontal line
	for i := 0; i < x; i++ {
		if i == 0 {
			z01.PrintRune(cornerFirst) // Print the first corner
		} else if i == x-1 {
			z01.PrintRune(cornerSecond) // Print the second corner
		} else {
			z01.PrintRune(midle) // Print the middle character
		}
	}
	// Move to the next line
	z01.PrintRune('\n')
}
