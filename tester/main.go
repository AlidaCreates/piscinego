package main

import (
	"fmt"
	"mypackage"
	//"github.com/01-edu/z01"
)

func main() {
	link := &mypackage.List{}

	mypackage.ListPushBack(link, "Hello")
	mypackage.ListPushBack(link, "man")
	mypackage.ListPushBack(link, "how are you")

	for link.Head != nil {
		fmt.Println(link.Head.Data)
		link.Head = link.Head.Next
	}
}
