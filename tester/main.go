package main

import (
	"fmt"
	"mypackage"
)

func main() {
	link := &mypackage.List{}

	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, 2)
	mypackage.ListPushBack(link, 3)
	mypackage.ListPushBack(link, 4)

	mypackage.ListReverse(link)

	it := link.Head

	for it != nil {
		fmt.Println(it.Data)
		it = it.Next
	}

	fmt.Println("Tail", link.Tail)
	fmt.Println("Head", link.Head)
}
