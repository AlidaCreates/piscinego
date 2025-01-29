package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	var insertValue string
	var order bool
	var inputString string

	for _, arg := range args {
		if len(arg) > 9 && arg[:9] == "--insert=" {
			insertValue = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insertValue = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			inputString = arg
		}
	}

	if insertValue != "" {
		inputString += insertValue
	}

	if order {
		inputString = manualSort(inputString)
	}

	printString(inputString)
}

func printHelp() {
	helpText := `--insert
  -i
         This flag inserts the string into the string passed as argument.
--order
  -o
         This flag will behave like a boolean, if it is called it will order the argument.`
	fmt.Println(helpText)
}

func manualSort(s string) string {
	runes := []rune(s)
	for i := 0; i < len(runes)-1; i++ {
		for j := 0; j < len(runes)-i-1; j++ {
			if runes[j] > runes[j+1] {
				runes[j], runes[j+1] = runes[j+1], runes[j]
			}
		}
	}
	return string(runes)
}

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
