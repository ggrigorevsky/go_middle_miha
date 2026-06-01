package concurrency_intensive

import (
	"fmt"
	"sync"
	"time"
)

func WorkerPool() {
	t := time.Now()

	parallelFactor := 3

	inCh := make(chan int)
	outCh := make(chan string)
	wg := &sync.WaitGroup{}

	go tasks(inCh)

	for i := 0; i < parallelFactor; i++ {
		wg.Add(1)
		go func(inCh <-chan int, id int) {
			defer wg.Done()
			for num := range inCh {
				worker(num, outCh, id)
			}
		}(inCh, i)
	}
	go func() {
		wg.Wait()
		close(outCh)
	}()

	for result := range outCh {
		fmt.Println(result)
	}

	fmt.Printf("\nОбщее время работы программы: %v\n", time.Since(t))

}

func tasks(inCh chan<- int) {
	for i := 0; i < 10; i++ {
		inCh <- i
	}
	close(inCh)
}

func worker(num int, outCh chan<- string, id int) {
	time.Sleep(1 * time.Second)
	square := num * num

	outCh <- fmt.Sprintf("Горутина %d: число %d, квадрат %d", id, num, square)
}
