package mypackage

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for _, ch := range tab {
		if f(ch) {
<<<<<<< HEAD
			return i + 1
		}
	}
	return 0
=======
			count++
		}
	}
	return count
>>>>>>> 07c74b5339ffccace8d1e67268e28aca40a93c11
}
