package main

import (
	"fmt"
	"mypackage"

	"github.com/01-edu/z01"
)

func main() {
	a1 := []string{"Hello", "how", "are", "you"}
	a2 := []string{"This", "is", "4", "you"}
	fmt.Println(mypackage.Any(mypackage.IsNumeric, a1))
	fmt.Println(mypackage.Any(mypackage.IsNumeric, a2))
	z01.PrintRune('\n')
}
