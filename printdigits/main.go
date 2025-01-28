package main

import (
	"mypackage"
	
	"github.com/01-edu/z01"
)

func main() {
	z01.PrintRune(mypackage.NRune("Hello!", 3))
	z01.PrintRune(mypackage.NRune("Salut!", 2))
	z01.PrintRune(mypackage.NRune("Bye!", -1))
	z01.PrintRune(mypackage.NRune("Bye!", 5))
	z01.PrintRune(mypackage.NRune("Ola!", 4))
	z01.PrintRune('\n')
}
