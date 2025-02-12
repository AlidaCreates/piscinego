package main

import (
	"fmt"
	"mypackage"
)

func PrintElem(node *mypackage.NodeL) {
	fmt.Println(node.Data)
}

func StringToInt(node *mypackage.NodeL) {
	node.Data = 2
}

func PrintList(l *mypackage.List) {
	it := l.Head
	for it != nil {
		fmt.Print(it.Data, "->")
		it = it.Next
	}
	fmt.Print("nil", "\n")
}

func main() {
	link := &mypackage.List{}

	mypackage.ListPushBack(link, 1)
	mypackage.ListPushBack(link, "hello")
	mypackage.ListPushBack(link, 3)
	mypackage.ListPushBack(link, "there")
	mypackage.ListPushBack(link, 23)
	mypackage.ListPushBack(link, "!")
	mypackage.ListPushBack(link, 54)

	PrintList(link)

	fmt.Println("--------function applied--------")
	mypackage.ListForEachIf(link, PrintElem, mypackage.IsPositiveNode)

	mypackage.ListForEachIf(link, StringToInt, mypackage.IsAlNode)

	fmt.Println("--------function applied--------")
	PrintList(link)

	fmt.Println()
}
