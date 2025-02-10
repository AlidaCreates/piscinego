package main

import (
	"fmt"
	"mypackage"
	//"github.com/01-edu/z01"
)

func main() {
	link := &mypackage.List{}

	mypackage.ListPushFront(link, "Hello")
	mypackage.ListPushFront(link, "man")
	mypackage.ListPushFront(link, "how are you")

	it := link.Head
	for it != nil {
		fmt.Print(it.Data, " ")
		it = it.Next
	}
	fmt.Println()
}
