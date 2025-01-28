package main

import (
	"fmt"

	"mypackage"
)

func main() {
	fmt.Println(mypackage.Compare("Hello!", "Hello!"))
	fmt.Println(mypackage.Compare("Salut!", "lut!"))
	fmt.Println(mypackage.Compare("Ola!", "Ol"))
}
