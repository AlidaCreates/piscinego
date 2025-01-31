package main

import (
	"mypackage"
)

func main() {
	a := mypackage.SplitWhiteSpaces("Hello how are you?")
	mypackage.PrintWordsTables(a)
}
