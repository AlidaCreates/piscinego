package main

import (
	"fmt"
	"mypackage"
	//"github.com/01-edu/z01"
)

func main() {
	link := &mypackage.List{}

	mypackage.ListPushFront(link, "Hello")
	mypackage.ListPushFront(link, "2")
	mypackage.ListPushFront(link, "you")
	mypackage.ListPushFront(link, "man")

	fmt.Println(mypackage.ListSize(link))
}
