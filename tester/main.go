package main

import (
	"fmt"
	"mypackage"
	//"github.com/01-edu/z01"
)

func main() {
	summary := "Burger Water Carrot Coffee Water Water Chips Carrot Carrot Burger Carrot Water"
	for index, element := range mypackage.ShoppingSummaryCounter(summary) {
		fmt.Println(index, "=>", element)
	}
}
