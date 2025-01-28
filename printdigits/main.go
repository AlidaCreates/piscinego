package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.IsPrintable("hello"))
	fmt.Println(mypackage.IsPrintable("hello\n"))
}
