package mypackage

import (
	"github.com/01-edu/z01"
)

func SortWordArr(a []string) []string {
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(a); j++ {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
			}
		} 
	}
	return a
}
