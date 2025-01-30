package mypackage

func SplitWhiteSpaces(s string) []string {
	var result []string
	var currentWord string

	for i := 0; i < len(s); i++ {
		// Check if the character is a whitespace (space, tab, or newline)
		if s[i] == ' ' || s[i] == '\t' || s[i] == '\n' {
			// If we have collected a word, add it to the result and reset the current word
			if len(currentWord) > 0 {
				result = append(result, currentWord)
				currentWord = "" // Reset the current word
			}
		} else {
			// Otherwise, append the current character to the current word
			currentWord += string(s[i])
		}
	}

	// If a word is left at the end (after the loop finishes), append it
	if len(currentWord) > 0 {
		result = append(result, currentWord)
	}

	return result
}
