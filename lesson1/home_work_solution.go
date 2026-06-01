package lesson1

import (
	"fmt"
	"math"
)

func HomeworkSolution() {
	var totalSecondsInput int

	fmt.Print("Введите количество секунд: ")
	fmt.Scan(&totalSecondsInput)

	// Конвертация времени
	days, hours, minutes, seconds := ConvertTime(totalSecondsInput)

	// Проверки
	evenCheck := IsEven(totalSecondsInput)
	fitsCheck := FitsInInt32(totalSecondsInput)

	// Вывод результатов
	fmt.Printf("\nРезультат:\n")
	fmt.Printf("%d секунд = %d день(дней), %d часов, %d минут, %d секунд.\n",
		totalSecondsInput, days, hours, minutes, seconds)

	fmt.Println("Проверки:")
	fmt.Printf("* Чётное: %v\n", evenCheck)
	fmt.Printf("* Помещается в int32: %v\n", fitsCheck)
}

// ConvertTimeSolution конвертирует общее количество секунд в дни, часы, минуты и секунды
func ConvertTimeSolution(totalSeconds int) (days, hours, minutes, seconds int) {
	const (
		secondsPerMinute = 60
		secondsPerHour   = 60 * secondsPerMinute
		secondsPerDay    = 24 * secondsPerHour
	)

	days = totalSeconds / secondsPerDay
	remainingSeconds := totalSeconds % secondsPerDay

	hours = remainingSeconds / secondsPerHour
	remainingSeconds %= secondsPerHour

	minutes = remainingSeconds / secondsPerMinute
	seconds = remainingSeconds % secondsPerMinute

	return days, hours, minutes, seconds
}

// IsEvenSolution - чет/нечет
func IsEvenSolution(num int) bool {
	return num%2 == 0
}

// FitsInInt32Solution годится для int32 систем
func FitsInInt32Solution(num int) bool {
	const (
		maxInt32 = math.MaxInt32
		minInt32 = math.MinInt32
	)
	return num >= minInt32 && num <= maxInt32
}
