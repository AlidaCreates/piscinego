package main

import (
	"fmt"
	"mypackage"
)

func main() {
	tab1 := []string{"Hello", "how", "are", "you"}
	tab2 := []string{"This", "1", "is", "4", "you"}
	answer1 := mypackage.CountIf(mypackage.IsNumeric, tab1)
	answer2 := mypackage.CountIf(mypackage.IsNumeric, tab2)
	fmt.Println(answer1)
	fmt.Println(answer2)
}
