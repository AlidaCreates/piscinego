package main

import "github.com/01-edu/z01"

func QuadB(x, y int) {
	if x > 0 && y > 0 {
		PrintHorizontalB(x, '/', '\\', '*') // Top border
		if y > 1 {
			for i := 1; i < y-1; i++ { // Middle lines
				PrintHorizontalB(x, '*', '*', ' ')
			}
			PrintHorizontalB(x, '\\', '/', '*') // Bottom border
		}
	}
}

func PrintHorizontalB(x int, cornerFirst, cornerSecond, middle rune) {
	for i := 0; i < x; i++ {
		if i == 0 {
			z01.PrintRune(cornerFirst)
		} else if i == x-1 {
			z01.PrintRune(cornerSecond)
		} else {
			z01.PrintRune(middle)
		}
	}
	z01.PrintRune('\n')
}
