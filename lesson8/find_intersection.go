package lesson8

import "fmt"

/*
 * Паттерн "каждому по указателю"
 *
 * Дано 2-х отсортированных массивов
 * Найти пересечение этих массивов (общие элементы)
 */

func findIntersection(arr1, arr2 []int) []int {
	var result []int
	i, j := 0, 0

	// Используем два указателя для обхода обоих массивов
	for i < len(arr1) && j < len(arr2) {
		if arr1[i] == arr2[j] {
			// Нашли общий элемент
			result = append(result, arr1[i])
			i++
			j++

			// Пропускаем дубликаты, если они есть
			for i < len(arr1) && arr1[i] == arr1[i-1] {
				i++
			}
			for j < len(arr2) && arr2[j] == arr2[j-1] {
				j++
			}
		} else if arr1[i] < arr2[j] {
			// Элемент в первом массиве меньше - двигаем указатель первого
			i++
		} else {
			// Элемент во втором массиве меньше - двигаем указатель второго
			j++
		}
	}

	return result
}

func FindIntersection() {
	arr1 := []int{1, 1, 1, 2, 3, 4, 5, 6}
	arr2 := []int{3, 4, 5, 6, 7, 8}

	fmt.Println("Массив 1:", arr1)
	fmt.Println("Массив 2:", arr2)

	fmt.Println("Пересечение:", findIntersection(arr1, arr2))
}
