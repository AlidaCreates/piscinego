package main

import "github.com/01-edu/z01"

// Define the point structure
type point struct {
	x int
	y int
}

// Function to modify point values
func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}

	setPoint(points)
	str := "x := %, y := % "
	args := []int{points.x, points.y}
	ind := 0
	for _, r := range str {
		if r == '%' {
			n := args[ind]
			if n == '0' {
				z01.PrintRune('0')
				return
			}
			if n < 0 {
				z01.PrintRune('-')
				n = -n
			}
			var digits [10000]rune
			idx := 0
			for n > 0 {
				runeInt := '0'
				for i := 0; i < n%10; i++ {
					runeInt++
				}
				digits[idx] = runeInt
				idx++
				n /= 10
			}
			for i := idx - 1; i >= 0; i-- {
				z01.PrintRune(digits[i])
			}
			ind++
		} else {
			z01.PrintRune(r)
		}
	}
}
