package main

import "github.com/01-edu/z01"

func QuadD(x, y int) {
	if x != 0 && y != 0 {
		PrintHorizontalD(x, 'A', 'C', 'B')
		if y > 1 {
			if y > 2 {
				for i := 1; i < y-1; i++ {
					PrintHorizontalD(x, 'B', 'B', ' ')
				}
			}
			PrintHorizontalD(x, 'A', 'C', 'B')
		}
	}
}

func PrintHorizontalD(x int, cornerFirst, cornerSecond, midle rune) {
	for i := 0; i < x; i++ {
		if i == 0 {
			z01.PrintRune(cornerFirst)
		} else if i == x-1 {
			z01.PrintRune(cornerSecond)
		} else {
			z01.PrintRune(midle)
		}
	}
	z01.PrintRune('\n')
}
