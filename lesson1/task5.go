package lesson1

import "fmt"

func Task5() {
	ChangeStructPointer()
}

type Data struct {
	value int
	title string
}

func ChangeStructPointer() {
	var d = &Data{value: 10}
	fmt.Println("Before:", d.value) // 10

	changeStructPointerFixed(d)

	fmt.Println("After:", d.value) // 10 (ожидалось 20)
}

func changeStructPointer(p *Data) {
	newData := &Data{value: 20}
	p = newData
}

func changeStructPointerFixed(p *Data) {
	p.value = 20 // Меняем данные, а не указатель. Разыменовывать не нужно, т.к. поле value уже имеет тип int, а не *int.
}
