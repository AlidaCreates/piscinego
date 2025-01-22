package mypackage

import (
	"github.com/01-edu/z01"

	"math/big"
)

func PrintNbrBig(n *big.Int) {
	if n.Cmp(big.NewInt(0)) == 0 {
		z01.PrintRune('0')
		return
	}
	if n.Cmp(big.NewInt(0)) < 0 {
		z01.PrintRune('-')
		n.Neg(n)
	}

	digits := []rune{}
	ten := big.NewInt(10)
	zero := big.NewInt(0)
	mod := new(big.Int)

	for n.Cmp(zero) > 0 {
		n.DivMod(n, ten, mod) // Divide n by 10 and get the remainder
		digits = append([]rune{rune(mod.Int64() + '0')}, digits...)
	}

	for _, digit := range digits {
		z01.PrintRune(digit)
	}
}

func main() {
	// Test cases
	PrintNbrBig(big.NewInt(-123))
	PrintNbrBig(big.NewInt(0))
	PrintNbrBig(big.NewInt(123))
	PrintNbrBig(big.NewInt(4461306533341943978))
	z01.PrintRune('\n')
}
