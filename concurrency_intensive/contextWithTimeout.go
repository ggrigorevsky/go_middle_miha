package concurrency_intensive

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

func TimeoutContext() {
	fmt.Println("started")
	fmt.Println(predictableFunc(context.Background()))
	fmt.Println("end")
}

func predictableFunc(ctx context.Context) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	start := time.Now()
	defer func() { fmt.Println(time.Since(start)) }()

	ch := make(chan int64, 1)

	go func() {
		ch <- unpredictableFunc()
		close(ch)
	}()

	select {
	case <-ctx.Done():
		return 0, fmt.Errorf("timeout error")
	case res := <-ch:
		return res, nil
	}
}

func unpredictableFunc() int64 {
	delay := rand.Intn(4)
	time.Sleep(time.Duration(delay) * time.Second)
	return 1
}
