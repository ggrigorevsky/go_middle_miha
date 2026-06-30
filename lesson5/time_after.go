package lesson5

import (
	"fmt"
	"time"
)

func TimeAfter() {
	fmt.Println("started")
	fmt.Println(predictableFuncTimer())
	fmt.Println("end")
}

func predictableFuncTimer() (int64, error) {
	start := time.Now()
	defer func() { fmt.Println(time.Since(start)) }()

	ch := make(chan int64, 1)

	go func() {
		ch <- unpredictableFunc()
		close(ch)
	}()

	// Используем time.After вместо context
	select {
	case <-time.After(2 * time.Second):
		return 0, fmt.Errorf("timeout")
	case res := <-ch:
		return res, nil
	}
}
