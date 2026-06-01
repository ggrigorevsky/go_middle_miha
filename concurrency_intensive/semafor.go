package concurrency_intensive

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func SemaforPattern() {
	files := []string{
		"file1.zip",
		"file2.pdf",
		"file3.mp4",
		"file4.iso",
		"file5.txt",
		"file6.jpg",
	}

	var wg sync.WaitGroup
	// Семафор для ограничения одновременных загрузок (макс 3)
	sem := make(chan struct{}, 3)

	fmt.Printf("Начинаем загрузку %d файлов (макс 3 параллельно)\n", len(files))

	for _, file := range files {
		wg.Add(1)
		go downloadFile(file, sem, &wg)
	}

	wg.Wait()
	fmt.Println("Все файлы загружены!")
}

func downloadFile(filename string, sem chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	// Занимаем слот в семафоре (ограничение параллельных загрузок)
	sem <- struct{}{}
	defer func() { <-sem }()

	// Имитация загрузки
	delay := time.Duration(rand.Intn(3)+1) * time.Second
	fmt.Printf("Начало загрузки %s\n", filename)
	time.Sleep(delay)

	fmt.Printf("Завершена загрузка %s (%v)\n", filename, delay)
}
