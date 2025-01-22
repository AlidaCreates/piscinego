package mypackage

import "github.com/01-edu/z01"

func PrintComb2() {
        for i := '0'; i <= '9'; i++ {
                for j := i + 1; j <= '9'; j++ {
                        z01.PrintRune(i)
						z01.PrintRune(j)
                        for k := '0'; k <= '9'; k++ {
                                if k != i && k != j {
                                        z01.PrintRune(j)
										z01.PrintRune(k)
                                        if i != '9' || j != '8' || k != '9' {
                                                z01.PrintRune(',')
                                                z01.PrintRune(' ')
                                        }
                                }
                        }
                }
        }
		z01.PrintRune('\n')
}
