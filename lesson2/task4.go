package lesson2

import "fmt"

func Task4() {
	ChangeSlice3()
}

func ChangeSlice3() {
	a := make([]int, 0, 10) // len=0 cap=10
	a = append(a, 1)
	changeSlice3(a)
	fmt.Println(a) // 1 эффект нет т.к. len исходного массива a - 1, а len массива из changeLise3 - 2.
	// Под капотом оба массива
}

func changeSlice3(a []int) {
	a = append(a, 2)
	//a[0] = 3 //- если раскоментировать эффект будет
}
