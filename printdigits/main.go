package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.IsAlpha("Hello! How are you?"))
	fmt.Println(mypackage.IsAlpha("HelloHowareyou"))
	fmt.Println(mypackage.IsAlpha("What's this 4?"))
	fmt.Println(mypackage.IsAlpha("Whatsthis4"))
}
