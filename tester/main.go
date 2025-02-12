package main

import (
	"fmt"
	"mypackage"
)

func main() {
	root := &mypackage.TreeNode{Data: "4"}
	mypackage.BTreeInsertData(root, "1")
	mypackage.BTreeInsertData(root, "7")
	mypackage.BTreeInsertData(root, "5")
	fmt.Println(root.Left.Data)
	fmt.Println(root.Data)
	fmt.Println(root.Right.Left.Data)
	fmt.Println(root.Right.Data)
}
