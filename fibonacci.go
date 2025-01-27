package mypackage

func Fibonacci(index int) int {
	if index < 0 {
		return -1
	}
	if index == 0 {
		return 0
	}
	index = index + RecursiveFactorial(index-1)
    return index
}
