package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.Index("Hello!", "l"))
	fmt.Println(mypackage.Index("Salut!", "alu"))
	fmt.Println(mypackage.Index("Ola!", "hOl"))
}
