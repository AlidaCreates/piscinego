package main

import (
	"github.com/01-edu/z01"
	"mypackage"
)

func main() {
	mypackage.PrintNbrBase(125, "0123456789")
	z01.PrintRune('\n')
	mypackage.PrintNbrBase(-125, "01")
	z01.PrintRune('\n')
	mypackage.PrintNbrBase(125, "0123456789ABCDEF")
	z01.PrintRune('\n')
	mypackage.PrintNbrBase(-125, "choumi")
	z01.PrintRune('\n')
	mypackage.PrintNbrBase(125, "aa")
	z01.PrintRune('\n')
	
}
