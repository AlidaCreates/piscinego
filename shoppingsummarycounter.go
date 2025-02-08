package mypackage

func ShoppingSummaryCounter(str string) map[string]int {
	strslice := []string{}
	var index int
	for i, char := range str {
		if char == ' ' {
			strslice = append(strslice, str[index:i])
			index = i + 1
		}
	}
	strslice = append(strslice, str[index:])
	counts := make(map[string]int)
	for _, num := range strslice {
		counts[num]++
	}
	return counts
}
