package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.IsNumeric("010203"))
	fmt.Println(mypackage.IsNumeric("01,02,03"))
}
