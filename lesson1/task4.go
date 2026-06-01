package lesson1

import "fmt"

func Task4() {
	ChangePointer()
}

func ChangePointer() {
	var p *int
	v := 10
	p = &v
	fmt.Println("Before:", *p) // 10
	changePointerFixed(p)      // не сработает
	fmt.Println("After:", *p)  // 10 (ожидалось 20)
}

func changePointer(p *int) {
	v := 20
	p = &v // важно: нельзя сделать &20 - ошибка компеляции
}

func changePointerFixed(p *int) {
	*p = 20
}
