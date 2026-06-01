package lesson1

import (
	"fmt"
	"math"
)

func Task1() {
	Uint32Overflow()
}

// Uint32Overflow Переполнение
func Uint32Overflow() { // максимальное значение
	var digit uint32 = math.MaxUint32
	fmt.Printf("max uint32: %d\n", digit)

	digit++                                 // переполнение
	fmt.Printf("переполнение: %d\n", digit) // 0

	var zero uint32 = 0
	zero--                                      // переполнение вниз
	fmt.Printf("переполнение вниз: %d\n", zero) // 4294967295

}
