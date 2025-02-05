package main

import "mypackage"

func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	mypackage.ForEach(mypackage.PrintNbr, a)
}
