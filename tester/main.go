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

	mypackage.ListPushBack(link, "a")
	mypackage.ListPushBack(link, "b")
	mypackage.ListPushBack(link, "c")
	mypackage.ListPushBack(link, "d")
	fmt.Println("-----first List------")
	PrintList(link)

	mypackage.ListPushBack(link2, "e")
	mypackage.ListPushBack(link2, "f")
	mypackage.ListPushBack(link2, "g")
	mypackage.ListPushBack(link2, "h")
	fmt.Println("-----second List------")
	PrintList(link2)

	fmt.Println("-----Merged List-----")
	mypackage.ListMerge(link, link2)
	PrintList(link)
}
