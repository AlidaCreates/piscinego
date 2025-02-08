package main

import "os"

const (
	mostNegative = -(mostPositive + 1)
	mostPositive = 1<<63 - 1
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		return
	}
	for _, arg := range args {
		for _, char := range arg {
			if !isValid(rune(char)) {
				return
			}
		}
	}
	x := atoi(args[0])
	y := atoi(args[2])
	operation := args[1]
	result := 0
	err := false
	// fmt.printerln(x, operation, y)
	switch operation {
	case "+":
		if 9223372036854775807-y < x {
			return
		}
		result = x + y
	case "-":
		if -9223372036854775808+y > x {
			return
		}
		result = x - y
	case "*":
		if y == 0 {
			printNbr(0)
			return
		}
		result, err = multiplyExact(x, y)
	case "/":
		if y == 0 {
			printer("No division by 0\n")
			return
		}
		result = x / y
	case "%":
		if y == 0 {
			printer("No modulo by 0\n")
			return
		}
		result = x % y
	}
	if err {
		return
	}
	printNbr(result)
	printer("\n")
}

func isValid(x rune) bool {
	if x >= 48 && x <= 57 {
		return true
	}
	switch x {
	case '+':
		return true
	case '-':
		return true
	case '*':
		return true
	case '/':
		return true
	case '%':
		return true
	}
	return false
}

func atoi(s string) int {
	neg := 1
	if s[0] == '-' {
		neg = -1
		s = s[1:]
	}
	if s[0] == '+' {
		s = s[1:]
	}
	result := 0
	if len(s) == 1 {
		return int(s[0]) - '0'
	}
	for len(s) != 1 {
		result += int(s[0]) - '0'
		result *= 10
		s = s[1:]
	}
	result += int(s[0]) - '0'
	return result * neg
}

func printNbr(n int) {
	reversedNumber := []int{}
	if n == -9223372036854775808 {
		printer(string('9'))
		n = 223372036854775808
	}
	if n < 0 {
		printer("-")
		n *= -1
	}
	if n == 0 {
		printer(string('0'))
		return
	}
	for n > 0 {
		reversedNumber = append(reversedNumber, n%10)
		// printer(string((n % 10) + 48))
		// printer(string('\n'))
		n /= 10
	}
	for i := 0; i < len(reversedNumber); i++ {
		printer(string(rune(48 + reversedNumber[len(reversedNumber)-i-1])))
	}
}

func printer(s string) {
	os.WriteFile("/dev/stdout", []byte(s), 100644)
}

func multiplyExact(a, b int) (int, bool) {
	result := a * b
	if a == 0 || b == 0 || a == 1 || b == 1 {
		return result, false
	}
	if a == mostNegative || b == mostNegative {
		return result, true
	}
	if result/b != a {
		return result, true
	}
	return result, false
}
