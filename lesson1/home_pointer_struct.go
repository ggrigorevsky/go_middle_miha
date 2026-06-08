package main

import "fmt"

type Number struct {
	value int
}

func main() {
	n := Number{}
	n.value = 10
	p := &n
	fmt.Println(p.value)
	changePointer(p)
	fmt.Println(p.value)
}
func changePointer(p *Number) {
	p.value = 20
}
