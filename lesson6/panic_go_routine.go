package lesson6

import (
	"fmt"
)

func PanicGoRoutineExample() {
	defer func() {
		fmt.Println("Recovered:", recover()) // Не сработает!
	}()

	// Фатальные ошибки (не ловятся recover):
	//go func() {
	//panic("в другой горутине")
	//}()
	// runtime.Goexit()
	//os.Exit(1)
	panic("обычная паника") // Ловится recover
}
