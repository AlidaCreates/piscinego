package mypackage

func FindNextPrime(nb int) int {
	if nb < 2 {
		return 1
		}
		for i := 2; i < nb/2; i++ {
		if nb%i == 0 {
			return FindNextPrime(nb + 1)
		}
	}  
	return nb
}
