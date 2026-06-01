package lesson2

import "fmt"

func Task2() {
	ChangeSlice()
}

func ChangeSlice() {
	a := []int{1, 2, 3} // len = 3, cap=10
	changeSlice(a)
	fmt.Println(a) // 1,5,3 эффект есть, поменяется второй элемент, т.к. под капотом оба слайса ссылаются на один и тот же массив
}

func changeSlice(a []int) {
	a[1] = 5
}
