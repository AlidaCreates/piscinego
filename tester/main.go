package main

import (
	"fmt"
	"mypackage"

	"github.com/01-edu/z01"
)

func main() {
	tab1 := []string{"Hello", "how", "are", "you"}
	tab2 := []string{"This", "1", "is", "4", "you"}
	fmt.Println(mypackage.CountIf(mypackage.IsNumeric, tab1))
	fmt.Println(mypackage.CountIf(mypackage.IsNumeric, tab2))
	z01.PrintRune('\n')
}
