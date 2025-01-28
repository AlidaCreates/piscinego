package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Printf("%c", mypackage.NRune("Hello!", 3))
}
