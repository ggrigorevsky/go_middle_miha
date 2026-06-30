package lesson8

import "fmt"

/*
 * Паттерн с двух сторон.
 *
 * Дан отсортированный массив
 * Получить отсортированный массив квадратов элементов исходного массива
 */

func ArrayOfSquares() {
	nums := []int{-4, -1, 0, 3, 10}

	l := 0
	r := len(nums) - 1

	results := make([]int, len(nums))
	for i := 0; i < len(nums); i++ {
		s1 := nums[l] * nums[l]
		s2 := nums[r] * nums[r]
		if s1 > s2 {
			l++
			results[len(nums)-i-1] = s1
		} else {
			r--
			results[len(nums)-i-1] = s2
		}

		if l == r {
			break
		}

	}

	fmt.Println(results)
}
