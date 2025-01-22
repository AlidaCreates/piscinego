package piscine

import "fmt"

func IsNegative(nb int) {
    if nb < 0 {
        fmt.Println("T") // Print 'T' if the number is negative
    } else {
        fmt.Println("F") // Print 'F' if the number is zero or positive
    }
}
