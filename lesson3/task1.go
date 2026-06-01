package lesson3

import "fmt"

func Task1() {
	fmt.Println(findCommonElements([]int{1, 2, 3, 4, 5}, []int{2, 5, 8, 1}))
}

func findCommonElements(arr1, arr2 []int) []int {
	// Используем пустую структуру для экономии памяти
	elements := make(map[int]struct{})

	// Добавляем элементы первого массива
	for _, num := range arr1 {
		elements[num] = struct{}{}
	}

	// Проверяем элементы второго массива
	var result []int
	for _, num := range arr2 {
		if _, exists := elements[num]; exists {
			result = append(result, num)
			// Удаляем, чтобы избежать дубликатов
			delete(elements, num)
		}
	}

	return result
}
