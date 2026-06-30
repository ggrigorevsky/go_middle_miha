package lesson8

import "fmt"

/*
 * Паттерн быстрый/медленный указатель.
 *
 * Дан отсортированный массив содержащий дубли
 * Получить массив из тех же элементов без дублей
 */

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// Медленный указатель - указывает на последний уникальный элемент
	slow := 0

	// Быстрый указатель - проходит по всему массиву
	for fast := 1; fast < len(nums); fast++ {
		// Если нашли новый уникальный элемент
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast] // Перемещаем уникальный элемент
		}
	}

	return slow + 1 // Длина нового массива
}

func RemoveDuplicates() {
	nums1 := []int{1, 1, 2, 2, 2, 3, 4, 4, 5}
	fmt.Println("Исходный массив:", nums1)
	newLength1 := removeDuplicates(nums1)
	fmt.Printf("Новая длина: %d\n", newLength1)
	fmt.Println("Массив после удаления дубликатов:", nums1[:newLength1])
}
