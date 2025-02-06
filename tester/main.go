package main

import (
	"fmt"
	"mypackage"

	"github.com/01-edu/z01"
)

func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(mypackage.Map(mypackage.IsPrime, a))
	z01.PrintRune('\n')
}
