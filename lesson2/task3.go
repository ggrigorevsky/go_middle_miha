package lesson2

import "fmt"

func Task3() {
	ChangeSlice2()
}

func ChangeSlice2() {
	a := []int{1, 2, 3} // len = 3, cap=3
	changeSlice2(a)
	fmt.Println(a) // 1,2,3 эффект нет т.к. в функции changeSlice поменяется новый массив. К массиву на который ссылается a в main он отношения не имеет.
}

func changeSlice2(a []int) {
	a = append(a, 4) // len=3 cap=6 - аллоцирован новый массив
	a[1] = 5
}
