package main

import (
	"fmt"
	"os"
)

func main() {
	s := os.Args[1:]
	for _, word := range s {
		if word == "01" || word == "galaxy" || word == "galaxy 01" {
			fmt.Println("Alert!!!")
			return
		}
	}
}
