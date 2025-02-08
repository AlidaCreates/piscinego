package main

import (
	"fmt"
	"mypackage"
)

func main() {
	result := []string{"a", "A", "1", "b", "B", "2", "c", "C", "3"}
	mypackage.SortWordArr(result)

	fmt.Println(result)
}
