package main

import (
	"fmt"
	"mypackage"
)

func main() {
	fmt.Println(mypackage.FoodDeliveryTime("burger"))
	fmt.Println(mypackage.FoodDeliveryTime("chips"))
	fmt.Println(mypackage.FoodDeliveryTime("nuggets"))
	fmt.Println(mypackage.FoodDeliveryTime("burger") + mypackage.FoodDeliveryTime("chips") + mypackage.FoodDeliveryTime("nuggets"))
}
