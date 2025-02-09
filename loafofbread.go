package mypackage

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	}
	if len(str) < 5 {
		return "Invalid Output\n"
	}

	var result []rune
	count := 0
	skipNext := false

	for _, char := range str {
		if char == ' ' || skipNext {
			skipNext = false
			continue
		}

		result = append(result, char)
		count++

		if count == 5 {
			result = append(result, ' ')
			count = 0
			skipNext = true
		}
	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return string(result) + "\n"
}
