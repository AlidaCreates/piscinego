package main

import (
        "fmt"
        "sort"
)

func main() {
        example := []int{0,1,2,3,4,5,6,7,8,9}
        sort.Sort(sort.Reverse(sort.IntSlice(example)))
        fmt.Println(example)
}