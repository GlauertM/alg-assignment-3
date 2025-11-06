package main

import (
	"fmt"
)

func findExtraLetter(s, t string) rune {
	hashMapA := make(map[rune]int)

	for _, ch := range t {
		hashMapA[ch]++
	}

	for _, ch := range s {
		hashMapA[ch]--
	}

	for key, value := range hashMapA {
		if value > 0 {
			return key
		}
	}

	return 0
}

func main() {
	fmt.Printf("%c\n", findExtraLetter("udzuio", "ouedziu"))
	fmt.Printf("%c\n", findExtraLetter("fe", "efx"))
	fmt.Printf("%c\n", findExtraLetter("ab", "ab"))
	fmt.Printf("%c\n", findExtraLetter("bbb", "bbbb"))
}
