package main

import (
	"fmt"
	"mypackage"
)

func main() {
	elems := []string{"Hello!", " How", " are", " you?"}
	fmt.Println(mypackage.BasicJoin(elems))
}
