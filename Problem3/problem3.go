package main

import (
	"fmt"
	"slices"
)

func feedAnimals(animals, food []int) int {
	if len(animals) == 0 || len(food) == 0 {
		return 0
	}
	slices.Sort(animals)
	slices.Sort(food)

	count := 0

	for _, f := range food {
		if len(animals) > count {
			if f >= animals[count] {
				count += 1
			}
		}
		if count == len(animals) {
			break
		}
	}
	return count
}

func main() {
	food := []int{2, 9, 12, 7, 8, 9, 4, 2, 4, 2}
	animals := []int{2, 9, 15, 12, 7, 8, 9, 4, 2, 4}
	fmt.Println("Всего животных:", len(animals))
	fmt.Println("Накормленно:", feedAnimals(animals, food))
}
