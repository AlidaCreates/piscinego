package main

import (
	"mypackage"

	"github.com/01-edu/z01"
)

func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	mypackage.ForEach(mypackage.PrintNbr, a)
	z01.PrintRune('\n')
}
