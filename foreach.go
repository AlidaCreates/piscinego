package mypackage

import "github.com/01-edu/z01"

func ForEach(f func(int), a []int) {
	for _, ch := range a {
		PrintNbr(ch)
		z01.PrintRune('\n')
	}
}
