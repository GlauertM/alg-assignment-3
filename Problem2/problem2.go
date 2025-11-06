package main

import (
	"fmt"
)

func copyTime(n, x, y int) int {
	l := 0
	r := (n - 1) * max(x, y)
	for l+1 < r {
		// ИСПРАВЛЕНИЕ: безопасное вычисление middle
		middle := l + (r-l)/2
		if middle/x+middle/y < n-1 {
			l = middle
		} else {
			r = middle
		}
	}
	return r + min(x, y)
}

// gcd (НОД) - Наибольший Общий Делитель (алгоритм Евклида)
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// lcm (НОК) - Наименьшее Общее Кратное
func lcm(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return (a / gcd(a, b)) * b
}

func copyTimeNOK(n, x, y int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return min(x, y)
	}

	//Время на первую копию
	t_first_copy := min(x, y)

	//Оставшиеся копии
	n_remaining := n - 1

	// Находим время t_parallel, используя формулу:
	// t_parallel = ceil( (n_remaining * НОК(x, y)) / (x/НОД + y/НОД) )

	g := int64(gcd(x, y))
	l := int64(lcm(x, y)) // НОК

	// Числитель: (n - 1) * НОК(x, y)
	numerator := int64(n_remaining) * l

	// Знаменатель: (x/НОД + y/НОД)
	denominator := (int64(x) / g) + (int64(y) / g)

	// Вычисляем "потолок" (ceiling) с помощью целочисленной арифметики
	// (A + B - 1) / B
	t_parallel := (numerator + denominator - 1) / denominator

	return t_first_copy + int(t_parallel)
}
func main() {
	n, x, y := 100, 5, 12
	fmt.Println(copyTime(n, x, y))
	fmt.Println(copyTimeNOK(n, x, y))
}
