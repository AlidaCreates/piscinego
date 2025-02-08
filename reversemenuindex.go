package mypackage

func ReverseMenuIndex(menu []string) []string {
	correctMenu := make([]string, len(menu))
	c := 0
	for i := len(menu) - 1; i > -1; i-- {
		correctMenu[c] = menu[i]
		c++
	}
	return correctMenu
}
