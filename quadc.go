package piscine

import "github.com/01-edu/z01"

func main() {
	piscine.QuadC(5,3)
}

func QuadC(x, y int) {
	if x != 0 && y != 0 {
		PrintHorizontal(x,'A','A','B')
		if y > 1 {
		    if y > 2{
		        for i := 1; i < y-1; i++{
		         	PrintHorizontal(x,'B','B',' ')
		        }
		    }
			PrintHorizontal(x,'C','C','B')
		}
	}
}

func PrintHorizontal(x int,cornerFirst, cornerSecond,midle rune) {
	for i := 0; i < x; i++ {
		if i == 0  {
			z01.PrintRune(cornerFirst)
		} else if i == x-1 {
			z01.PrintRune(cornerSecond)
		} else {
			z01.PrintRune(midle)
		}
	}
	z01.PrintRune('\n')
}
