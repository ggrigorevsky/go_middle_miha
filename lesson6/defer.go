package lesson6

import "fmt"

func ExampleDefer() {
	i1 := 10
	k := 20
	i2 := &k

	defer func() {
		printInt("i1", i1) // 1010
	}()
	defer printInt("i2 as val", *i2)           // 20
	defer printIntPointer("i2 as pointer", i2) // 2020

	i1 = 1010
	*i2 = 2020
}

func printInt(v string, i int) {
	fmt.Printf("%s=%d\n", v, i)
}

func printIntPointer(v string, i *int) {
	fmt.Printf("%s=%d\n", v, *i)
}
