package mypackage

func DescendAppendRange(max, min int) []int {
	arr := []int{}
	for i := max; i > min; i-- {
		arr = append(arr, i)
	}
	return arr
}
