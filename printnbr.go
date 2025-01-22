package mypackage

import (
        "fmt"
        "github.com/01-edu/z01"
)

// PrintNbr prints an integer n passed as a parameter
func PrintNbr(n int) {
        // Handle negative numbers
        if n < 0 {
                z01.PrintRune('-')
                n = -n // Convert to positive for processing digits
        }

        // Handle zero case separately
        if n == 0 {
                z01.PrintRune('0')
                return
        }

        // Print digits in reverse order
        var digits []rune
        for n > 0 {
                digit := rune(n % 10 + '0')
                digits = append(digits, digit)
                n /= 10
        }

        // Print digits from the least significant digit
        for _, digit := range digits {
                z01.PrintRune(digit)
        }
}

func main() {
        PrintNbr(-123)
        PrintNbr(0)
        PrintNbr(123)
        z01.PrintRune('\n')
}