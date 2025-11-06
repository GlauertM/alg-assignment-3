package main

import "fmt"

// Сортировку Шелла
// Классическая последовательность шагов (n/2, n/4, ...)
func shellSort(arr []int) {
	n := len(arr)
	for gap := n / 2; gap > 0; gap /= 2 {
		for i := gap; i < n; i++ {
			temp := arr[i]
			j := i

			for j >= gap && arr[j-gap] > temp {
				arr[j] = arr[j-gap]
				j -= gap
			}

			arr[j] = temp
		}
	}
}

func findTwoSum(arr []int, target int) []int {

	shellSort(arr)

	left := 0
	right := len(arr) - 1

	for left < right {
		sum := arr[left] + arr[right]

		if sum == target {
			return []int{arr[left], arr[right]}
		} else if sum < target {
			left++
		} else {
			right--
		}
	}

	return []int{}
}

func main() {
	// Пример 1: Пара существует
	nums1 := []int{3, 5, 2, -4, 8, 11}
	target1 := 7

	arr1 := make([]int, len(nums1))
	copy(arr1, nums1)

	result1 := findTwoSum(arr1, target1)
	fmt.Printf("Массив: %v, Target: %d\n", nums1, target1)
	fmt.Printf("Найденная пара: %v\n", result1)

	fmt.Println("---")

	// Пример 2: Пара не существует
	nums2 := []int{1, 2, 3, 9}
	target2 := 8

	arr2 := make([]int, len(nums2))
	copy(arr2, nums2)

	result2 := findTwoSum(arr2, target2)
	fmt.Printf("Массив: %v, Target: %d\n", nums2, target2)
	fmt.Printf("Найденная пара: %v\n", result2)

	fmt.Println("---")

	// Пример 3: Элементы повторяются
	nums3 := []int{10, 4, 1, 1, 9, 5, 2, 2}
	target3 := 12

	arr3 := make([]int, len(nums3))
	copy(arr3, nums3)

	result3 := findTwoSum(arr3, target3)
	fmt.Printf("Массив: %v, Target: %d\n", nums3, target3)
	fmt.Printf("Найденная пара: %v\n", result3)
}
