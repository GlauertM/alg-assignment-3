package main

import (
	"fmt"
	"slices"
)

func groupAnagrams(strs []string) [][]string {

	// Ключ - отсортированная строка
	// Значение - срез всех ее анаграмм
	groups := make(map[string][]string)

	for _, s := range strs {

		b := []byte(s)

		slices.Sort(b)

		key := string(b)

		groups[key] = append(groups[key], s)
	}

	result := make([][]string, 0, len(groups))

	for _, group := range groups {
		result = append(result, group)
	}

	return result
}

func main() {
	// Пример 1
	strs1 := []string{"eat", "tea", "pool", "loop", "polo", "tan", "ate", "nat", "bat"}
	fmt.Printf("Входные данные: %v\n", strs1)
	fmt.Printf("Выходные данные: %v\n", groupAnagrams(strs1))

	fmt.Println("---")

	// Пример 2
	strs2 := []string{"won", "now", "aaa", "ooo", "ooo"}
	fmt.Printf("Входные данные: %v\n", strs2)
	fmt.Printf("Выходные данные: %v\n", groupAnagrams(strs2))

	fmt.Println("---")

	// Пример 3 (пустая строка)
	strs3 := []string{""}
	fmt.Printf("Входные данные: %v\n", strs3)
	fmt.Printf("Выходные данные: %v\n", groupAnagrams(strs3))

	fmt.Println("---")

	// Пример 4 (один элемент)
	strs4 := []string{"a"}
	fmt.Printf("Входные данные: %v\n", strs4)
	fmt.Printf("Выходные данные: %v\n", groupAnagrams(strs4))
}
