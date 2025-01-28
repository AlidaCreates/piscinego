package main

import (
	"github.com/01-edu/z01"
	"mypackage"
)

func main() {
	z01.PrintRune(mypackage.LastRune("Hello!"))
	z01.PrintRune(mypackage.LastRune("Salut!"))
	z01.PrintRune(mypackage.LastRune("Ola!"))
	z01.PrintRune('\n')
}