package main

import (
	"fmt"
)

func main() {
	fmt.Print("Введите количество секунд: ")

	var totalSeconds int
	n, err := fmt.Scan(&totalSeconds)
	if err != nil || n != 1 {
		fmt.Println("Ошибка: введите целое число!")
		return
	}

	days, hours, minutes, seconds := ConvertTime(totalSeconds)

	fmt.Printf("\n✅ Результат:\n")
	fmt.Printf("%d секунд = %d %s, %d %s, %d %s, %d %s\n",
		totalSeconds,
		days, Plural(days, "день", "дня", "дней"),
		hours, Plural(hours, "час", "часа", "часов"),
		minutes, Plural(minutes, "минута", "минуты", "минут"),
		seconds, Plural(seconds, "секунда", "секунды", "секунд"))
}

// ConvertTime разбивает секунды на дни/часы/минуты/секунды
func ConvertTime(totalSeconds int) (days, hours, minutes, seconds int) {
	const (
		secondsPerMinute = 60
		secondsPerHour   = 60 * secondsPerMinute
		secondsPerDay    = 24 * secondsPerHour
	)

	days = totalSeconds / secondsPerDay
	remaining := totalSeconds % secondsPerDay

	hours = remaining / secondsPerHour
	remaining %= secondsPerHour

	minutes = remaining / secondsPerMinute
	seconds = remaining % secondsPerMinute

	return days, hours, minutes, seconds
}

// Plural выбирает правильную форму слова в зависимости от числа (русс. язык)
func Plural(n int, form1, form2, form3 string) string {
	if n == 0 {
		return form3 // "0 секунд", "0 дней" и т.д.
	}
	lastTwo := n % 100
	lastOne := n % 10

	switch {
	case lastTwo >= 11 && lastTwo <= 19:
		return form3
	case lastOne == 1:
		return form1
	case lastOne >= 2 && lastOne <= 4:
		return form2
	default:
		return form3
	}
}
