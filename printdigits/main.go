package main

import (
	"fmt"
	"mypackage"
)

func main() {
	s := "HelloHAhowHAareHAyou?"
	fmt.Printf("%#v\n", mypackage.Split(s, "HA"))
}
