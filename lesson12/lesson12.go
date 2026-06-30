package lesson12

import (
	"fmt"
	"net/http"
	"sync"
)

func URLs() {
	inputData := []string{"https://mail.ru", "http://ya.ru", "http://wrong_address.ru"}
	inputChan := make(chan *Item)

	outputData := make([]*Item, len(inputData))

	go func() {
		for index, url := range inputData {
			item := &Item{
				Url:   url,
				Index: index,
			}
			inputChan <- item
		}
		close(inputChan)
	}()

	mu := &sync.Mutex{}

	result := WorkerPool(mu, outputData, inputChan)

	fmt.Println(result)

}

func WorkerPool(mu *sync.Mutex, outputData []*Item, inputChan chan *Item) []*Item {
	ParallelFactor := 3
	wg := sync.WaitGroup{}

	for i := 0; i < ParallelFactor; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range inputChan {
				fmt.Println("worker", item.Index, item.Url)
				mu.Lock()
				itemRes := getItemWithCode(item.Url, item.Index)
				fmt.Println(*itemRes)
				outputData[item.Index] = itemRes
				mu.Unlock()
			}
		}()
		wg.Wait()
	}

	return outputData
}

func getItemWithCode(url string, index int) *Item {
	resp, err := http.Get(url)
	defer func() {
		if resp != nil {
			resp.Body.Close()
		}
	}()

	if err != nil {
		return &Item{
			Url:      url,
			Index:    index,
			HttpCode: 500,
		}
	}

	return &Item{
		Url:      url,
		Index:    index,
		HttpCode: resp.StatusCode,
	}
}

type Item struct {
	Url      string
	Index    int
	HttpCode int
}
