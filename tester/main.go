package main

import (
	"fmt"
	"mypackage"
)

func PrintList(l *mypackage.NodeI) {
	it := l
	for it != nil {
		fmt.Print(it.Data, " -> ")
		it = it.Next
	}
	fmt.Print(nil, "\n")
}

func listPushBack(l *mypackage.NodeI, data int) *mypackage.NodeI {
	n := &mypackage.NodeI{Data: data}

	if l == nil {
		return n
	}
	iterator := l
	for iterator.Next != nil {
		iterator = iterator.Next
	}
	iterator.Next = n
	return l
}

func main() {

	var link *mypackage.NodeI

	link = listPushBack(link, 1)
	link = listPushBack(link, 4)
	link = listPushBack(link, 9)

	PrintList(link)

	link = mypackage.SortListInsert(link, -1)
	link = mypackage.SortListInsert(link, 88)
	PrintList(link)
}
