package lesson2

import "fmt"

func Task1() {
	GetChunks()
}

func GetChunks() {
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Println("Чанки по 3:")
	for i, chunk := range getChunks(data, 3) {
		fmt.Printf("Чанк %d: %v\n", i, chunk)
	}

	fmt.Println("\nЧанки по 4:")
	for i, chunk := range getChunks(data, 4) {
		fmt.Printf("Чанк %d: %v\n", i, chunk)
	}
}

func getChunks(slice []int, chunkSize int) [][]int {
	if chunkSize <= 0 {
		return [][]int{}
	}

	var chunks [][]int
	for i := 0; i < len(slice); i += chunkSize {
		end := i + chunkSize
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}
