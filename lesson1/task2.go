package lesson1

import "fmt"

// Остаток от деления
func Task2() {
	Clocks()
}
func Clocks() {
	for hour := 0; hour < 24; hour++ {
		hour12 := hour % 12
		if hour12 == 0 {
			hour12 = 12
		}
		fmt.Printf("%02d:00 = %s\n", hour, Plural(hour12, "час", "часа", "часов"))
		fmt.Printf("%d:00 = %s\n", hour, Plural(hour12, "час", "часа", "часов"))
	}
}

func Plural(n int, forms ...string) string {
	if len(forms) != 3 {
		return fmt.Sprintf("%d", n)
	}

	// Правило для русского языка:
	// 1, 21, 31... (но не 11, 111...) - форма 1
	// 2-4, 22-24... (но не 12-14...) - форма 2
	// остальные - форма 3

	// Получаем последние две цифры
	absN := n
	if absN < 0 {
		absN = -absN
	}
	lastTwo := absN % 100
	lastOne := absN % 10

	var formIndex int

	if lastTwo >= 11 && lastTwo <= 19 {
		// 11-19 всегда используют форму 3
		formIndex = 2
	} else {
		switch lastOne {
		case 1:
			formIndex = 0 // 1, 21, 31...
		case 2, 3, 4:
			formIndex = 1 // 2-4, 22-24, 32-34...
		default:
			formIndex = 2 // 0, 5-9, 10, 11-19, 20, 25-30...
		}
	}

	return fmt.Sprintf("%d %s", n, forms[formIndex])
}
