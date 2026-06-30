package lesson6

import "fmt"

func PanicExample() {
	defer func() {
		fmt.Println("recover:", recover())
	}()
	A()
}

func A() {
	defer fmt.Println("defer A")
	fmt.Println("call A")
	B()
}

func B() {
	defer fmt.Println("defer B")
	fmt.Println("call B")
	C()
}

func C() {
	defer fmt.Println("defer C")
	fmt.Println("call C")
	panic("panic in C")
}

/*
Вывод:
call A
call B
call C
defer C
defer B
defer A
recover: panic in C
*/
