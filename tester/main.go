package main

import (
	"fmt"
	"mypackage"
	//"github.com/01-edu/z01"
)
type List = mypackage.List
type Node = mypackage.NodeL

func PrintList(l *List) {
	link := l.Head
	for link != nil {
		fmt.Print(link.Data, " -> ")
		link = link.Next
	}
	fmt.Println(nil)
}

func main() {
	link := &List{}

	mypackage.ListPushBack(link, "I")
	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, "something")
	mypackage.ListPushBack(link, 2)

	fmt.Println("------list------")
	PrintList(link)
	mypackage.ListClear(link)
	fmt.Println("------updated list------")
	PrintList(link)
}
