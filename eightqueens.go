package mypackage

import "github.com/01-edu/z01"

func EightQueens() {
	hashmap := []rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
	var recursion func(depth int, plus [8]int, minus [8]int, result [8]int)
	recursion = func(depth int, plus [8]int, minus [8]int, result [8]int) {
	loop:
		for i := 1; i < 9; i++ {
			for j := 0; j < 8; j++ {
				if result[j] == i {
					continue loop
				}
			}
			newPlus := [8]int{}
			lenPlus := 0
			for j := 0; j < len(plus); j++ {
				if plus[j] > 0 {
					lenPlus++
					plusDir := plus[j] + 1
					if plusDir < 9 {
						newPlus[lenPlus] = plusDir
						if plusDir == i {
							continue loop
						}
					}
				}
			}
			newMinus := [8]int{}
			lenMinus := 0
			for j := 0; j < len(minus); j++ {
				if minus[j] > 0 {
					lenMinus++
					minusDir := minus[j] - 1
					if minusDir > 0 {
						newMinus[lenMinus] = minusDir
						if minusDir == i {
							continue loop
						}
					}
				}
			}
			result[depth-1] = i
			if depth < 8 {
				newPlus[lenPlus+1] = i
				newMinus[lenMinus+1] = i
				recursion(depth+1, newPlus, newMinus, result)
			} else if depth == 8 {
				for j := 0; j < 8; j++ {
					z01.PrintRune(hashmap[result[j]])
				}
				z01.PrintRune('\n')
				return
			}
		}
	}
	recursion(1, [8]int{}, [8]int{}, [8]int{})
}
