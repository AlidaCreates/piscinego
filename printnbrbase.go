package mypackage

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	size := len(base)
	runes := []rune(base)
	isvalid := true
	if size < 2 {
		isvalid = false
	} else {
		for i := 0; i < size; i++ {
			if runes[i] == '-' || runes[i] == '+' {
				isvalid = false
				break
			}
			for j := i + 1; j < size; j++ {
				if runes[i] == runes[j] {
					isvalid = false
					i = size
					break
				}
			}
		}
	}
	if !isvalid {
		z01.PrintRune('N')
		z01.PrintRune('V')
	} else {
		if nbr == 0 {
			z01.PrintRune(runes[0])
		} else {
			if nbr < 0 {
				z01.PrintRune('-')
			}
			PrintSym(nbr, runes, size)
		}
	}
}

func PrintSym(n int, runes []rune, size int) {
	if n/size != 0 {
		PrintSym(n/size, runes, size)
	}
	index := n % size
	if index < 0 {
		index = -index
	}
	z01.PrintRune(runes[index])
}
