package mypackage

func LoafOfBread(str string) string {
	if len(str) < 5 {
		return "Invalid Output\n"
	}
	result := ""
	tempstring := ""
	for i := 0; i < len(str); i++ {
		char := str[i]
		if char != ' ' {
			tempstring += string(char)
			if len(tempstring) == 5 {
				if len(str) == 5 {
					result += tempstring
				} else {
					result += tempstring + " "
				}
				tempstring = ""
				i++
			}
		}
	}
	return result + tempstring + "\n"
}
