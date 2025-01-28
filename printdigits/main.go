package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.TrimAtoi("12345"))
	fmt.Println(mypackage.TrimAtoi("str123ing45"))
	fmt.Println(mypackage.TrimAtoi("012 345"))
	fmt.Println(mypackage.TrimAtoi("Hello World!"))
	fmt.Println(mypackage.TrimAtoi("sd+x1fa2W3s4"))
	fmt.Println(mypackage.TrimAtoi("sd-x1fa2W3s4"))
	fmt.Println(mypackage.TrimAtoi("sdx1-fa2W3s4"))
	fmt.Println(mypackage.TrimAtoi("sdx1+fa2W3s4"))
}
