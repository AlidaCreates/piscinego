package main

import (
	"fmt"

	"mypackage"

	//"github.com/01-edu/z01"
)

func main() {
	steps := mypackage.CollatzCountdown(12)
	fmt.Println(steps)
}
