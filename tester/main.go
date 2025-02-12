package main

import (
	"fmt"
	"mypackage"
)

func PrintList(l *mypackage.List) {
	it := l.Head
	for it != nil {
		fmt.Print(it.Data, " -> ")
		it = it.Next
	}

	fmt.Print(nil, "\n")
}

func main() {
	link := &mypackage.List{}
	link2 := &mypackage.List{}

	fmt.Println("----normal state----")
	mypackage.ListPushBack(link2, 1)
	PrintList(link2)
	mypackage.ListRemoveIf(link2, 1)
	fmt.Println("------answer-----")
	PrintList(link2)
	fmt.Println()

	fmt.Println("----normal state----")
	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, "Hello")
	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, "There")
	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, "How")
	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, "are")
	mypackage.ListPushBack(link, "you")
	mypackage.ListPushBack(link, 1)
	PrintList(link)

	mypackage.ListRemoveIf(link, 1)
	fmt.Println("------answer-----")
	PrintList(link)
}
