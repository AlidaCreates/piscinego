package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.IsUpper("hello"))
	fmt.Println(mypackage.IsUpper("hello!"))
}
