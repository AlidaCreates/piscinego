package piscine

import "github.com/01-edu/z01"

func main() {
	piscine.QuadA(5,3)
}

func QuadA(x, y int) {
	if x != 0 && y != 0 {
		PrinHorizontal(x)
		if y > 1 {
			PrintVertical(x, y)
			PrinHorizontal(x)
		}
	}
}

func PrinHorizontal(x int) {
	for i := 0; i < x; i++ {
		if i == 0 || i == x-1 {
			z01.PrintRune('o')
		} else {
			z01.PrintRune('-')
		}
	}
	z01.PrintRune('\n')
}

func PrintVertical(x, y int) {
	for i := 1; i < y-1; i++ {
		z01.PrintRune('|')
		for j := 1; j < x-1; j++ {
			z01.PrintRune(' ')
		}
		if x>1 {
			z01.PrintRune('|')
		}
		z01.PrintRune('\n')
	}
}
å
