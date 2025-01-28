package mypackage

func IsAlpha(s string) bool {
	for _, char := range s {
		if !(char >= 'A' && char <= 'Z') && // Uppercase letters
			!(char >= 'a' && char <= 'z') && // Lowercase letters
			!(char >= '0' && char <= '9') { // Digits
			return false
		}
	}
	return true
}
