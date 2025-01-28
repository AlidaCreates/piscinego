package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.IsUpper("HELLO"))
	fmt.Println(mypackage.IsUpper("HELLO!"))

}
