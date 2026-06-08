package main

import "fmt"

func main() {
	v := 10
	p := &v
	fmt.Println("До", *p)
	changePointer(p)
	fmt.Println("После", *p)

}
func changePointer(p *int) {
	*p = 20
}
