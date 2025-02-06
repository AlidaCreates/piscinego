package mypackage

import (
	"github.com/01-edu/z01"
)

func SortWordArr(a []string) {
	for i := 0; i < len(a); i++ {
		if a[i] > a[i+1] {
			a[i], a[i+1] = a[i+1], a[i]
		}
	}
}
