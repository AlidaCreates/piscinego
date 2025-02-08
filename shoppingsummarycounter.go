package mypackage

func ShoppingSummaryCounter(str string) map[string]int {
	var result []string
	sep := " "
	sepLen := len(sep)
	start := 0

	for i := 0; i <= len(str) - sepLen; i++ {
		if str[i:i+sepLen] == sep {
			result = append(result, str[start:i])
			start = i + sepLen
		}
	}
	shoplist := make(map[string]int)
	for _, ch := range result {
		shoplist[ch]++
	}
	return shoplist
}
