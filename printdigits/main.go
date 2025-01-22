package main
import "github.com/01-edu/z01"

func main() {
	list := []rune {'0','1','2','3','4','5','6','7','8','9'}
	list := []rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
	for i := 0; i < 10; i++ {
		z01.PrintRune(list[i])
	}
	z01.PrintRune('\n')
}

