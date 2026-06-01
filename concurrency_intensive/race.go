package concurrency_intensive

import (
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu    sync.Mutex
	value int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()   // Блокировка мьютекса
	c.value++     // Критическая секция
	c.mu.Unlock() // Разблокировка
}

func (c *SafeCounter) UnsaveIncrement() {
	c.value++
}

func Race() {
	counter := SafeCounter{}

	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			//counter.Increment()
			counter.UnsaveIncrement()
		}()
	}

	wg.Wait()
	fmt.Println(counter.value) // Всегда 1000 для counter.Increment() и <= 1000 для counter.UnsaveIncrement()
}
