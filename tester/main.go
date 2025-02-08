package main

import (
	"fmt"
	"mypackage"
)

func main() {
	a := []int{1, 2, 3, 1, 2, 3, 4}
	unmatch := mypackage.Unmatch(a)
	fmt.Println(unmatch)
}
