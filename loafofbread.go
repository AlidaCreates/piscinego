package mypackage

import (
	"github.com/01-edu/z01"
)

func LoafOfBread(str string) {
	// If the string length is less than 5, print "Invalid Output\n"
	if len(str) < 5 {
		z01.PrintRune('I')
		z01.PrintRune('n')
		z01.PrintRune('v')
		z01.PrintRune('a')
		z01.PrintRune('l')
		z01.PrintRune('i')
		z01.PrintRune('d')
		z01.PrintRune(' ')
		z01.PrintRune('O')
		z01.PrintRune('u')
		z01.PrintRune('t')
		z01.PrintRune('p')
		z01.PrintRune('u')
		z01.PrintRune('t')
		z01.PrintRune('\n')
		return
	}

	i := 0
	for i < len(str) {
		// Skip spaces
		if str[i] == ' ' {
			i++
			continue
		}

		// Print the next 5 characters if available
		if i+5 <= len(str) {
			for j := 0; j < 5; j++ {
				z01.PrintRune(rune(str[i+j]))
			}
			i += 5
		} else {
			// Break if less than 5 characters are remaining
			break
		}

		// Skip the next character after printing 5 characters
		if i < len(str) {
			i++
		}
	}

	// Print a newline at the end of output
	z01.PrintRune('\n')
}
