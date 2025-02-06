package mypackage

func ForEach(f func(int), a []int) {
	for _, ch := range a {
		PrintNbr(ch)
		
	}
}
