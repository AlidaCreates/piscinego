package main

import (
	"fmt"
	"mypackage"
)

func main() {
	link := &mypackage.List{}

	mypackage.ListPushBack(link, "1")
	mypackage.ListPushBack(link, "2")
	mypackage.ListPushBack(link, "3")
	mypackage.ListPushBack(link, "5")

	mypackage.ListForEach(link, mypackage.Add2_node)

	it := link.Head
	for it != nil {
		fmt.Println(it.Data)
		it = it.Next
	}
}
