package main

import (
	"fmt"
	"mypackage"
	//"github.com/01-edu/z01"
)

func main() {
	link := &mypackage.List{}
	link2 := &mypackage.List{}

	mypackage.ListPushBack(link, "three")
	mypackage.ListPushBack(link, 3)
	mypackage.ListPushBack(link, "1")

	fmt.Println(mypackage.ListLast(link))
	fmt.Println(mypackage.ListLast(link2))
}
