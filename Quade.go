package main

import "github.com/01-edu/z01"

// func main() {
// 	QuadE(5, 3)
// 	QuadE(5, 1)
// 	QuadE(1, 1)
// 	QuadE(1, 5)
// }
func QuadE(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	PrintHorizontalE(x, 'A', 'C', 'B')
	if y > 1 {
		if y > 2 {
			for i := 1; i < y-1; i++ {
				PrintHorizontalE(x, 'B', 'B', ' ')
			}
		}
		PrintHorizontalE(x, 'C', 'A', 'B')
	}
}
func PrintHorizontalE(x int, cornerFirst, cornerSecond, middle rune) {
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