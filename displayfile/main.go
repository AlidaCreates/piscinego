package main

import (
	"fmt"
	"os"
)

func main() {
	num := len(os.Args[1:])
	if num <= 0 {
		fmt.Println("File name missing")
	} else if num >= 2 {
		fmt.Println("Too many arguments")
	} else {
		data,err := os.ReadFile(os.Args[1])
		if err != nil {
			fmt.Printf("Error occurs: %s",err)
			return
		}
		fmt.Println(string(data))
	}
}
