package main

import "fmt"

func binarySearchSqrt(target int) int {
	l := 0
	r := target
	for l <= r {
		middle := (l + r) / 2
		if middle*middle > target {
			r = middle - 1
			continue
		}
		if middle*middle < target {
			l = middle + 1
			continue
		}
		return middle
	}
	return r
}

func main() {

	fmt.Println(binarySearchSqrt(990))
}
