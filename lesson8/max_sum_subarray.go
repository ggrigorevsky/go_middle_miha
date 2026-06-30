package lesson8

import "fmt"

/*
 * Паттерн "плавающее окно"
 *
 * Дан массив целых чисел длиной n и число k.
 * Найти максимальную сумму подмассива длиной ровно k элементов.
 */

func MaxSumSubarray() {
	arr := []int{4, 2, 1, 7, 8, 1, 2, 8}
	k := 3

	result := maxSumSubarray(arr, k)
	fmt.Printf("Максимальная сумма подмассива длиной %d: %d\n", k, result)
}

func maxSumSubarray(arr []int, k int) int {
	if len(arr) < k {
		return 0
	}

	// Вычисляем сумму первого окна
	currentSum := 0
	for i := 0; i < k; i++ {
		currentSum += arr[i]
	}

	maxSum := currentSum

	// Сдвигаем окно и обновляем суммы
	for i := k; i < len(arr); i++ {
		// Добавляем новый элемент и убираем самый левый элемент окна
		currentSum = currentSum + arr[i] - arr[i-k]

		// Обновляем максимальную сумму при необходимости
		if currentSum > maxSum {
			maxSum = currentSum
		}
	}

	return maxSum
}
