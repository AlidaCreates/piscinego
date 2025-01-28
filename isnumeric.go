package mypackage

func IsNumeric(s string) bool {
	for _, char := range s {
		if !(char >= '0' && char <= '9') { // Digits
			return false
		}
	}
	return true
}
