package concurrency_intensive

import (
	"fmt"
	"sync"
	"time"
)

func processNumber(id int, num int, wg *sync.WaitGroup, result chan<- string) {
	defer wg.Done()

	// Имитация сложных вычислений
	time.Sleep(1 * time.Second)
	square := num * num

	result <- fmt.Sprintf("Горутина %d: число %d, квадрат %d", id, num, square)
}

func WorkerPoolBuffer() {
	t := time.Now()

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	result := make(chan string, len(numbers))
	var wg sync.WaitGroup

	// Запускаем горутины для обработки
	for i, num := range numbers {
		wg.Add(1)
		go processNumber(i, num, &wg, result)
	}

	wg.Wait()
	close(result)

	// Выводим результаты
	for res := range result {
		fmt.Println(res)
	}

	fmt.Printf("\nОбщее время работы программы: %v\n", time.Since(t))
}
