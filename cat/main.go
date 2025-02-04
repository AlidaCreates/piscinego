package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) == 1 {
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			fmt.Println("error:", err)
		}
	} else {
		for _, filename := range os.Args[1:] {
			file, err := os.Open(filename)
			if err != nil {
				fmt.Printf("error: %s in %v", filename, err)
				continue
			}
			_, err = io.Copy(os.Stdout, file)
			if err != nil {
				fmt.Print("error")
			}
			file.Close()
		}
	}
}
