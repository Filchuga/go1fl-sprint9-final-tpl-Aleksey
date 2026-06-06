package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size == 0 {
		return nil
	}

	result := make([]int, size)
	for i := 0; i < size; i++ {
		result[i] = rand.Int()
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	var wg sync.WaitGroup
	totalLength := len(data)
	chunkSize := totalLength / CHUNKS
	remainder := totalLength % CHUNKS
	chunksMax := make([]int, CHUNKS)

	chunks := make([][]int, CHUNKS)
	currentPos := 0

	for i := 0; i < CHUNKS; i++ {
		size := chunkSize
		if i < remainder {
			size++
		}
		start := currentPos
		end := currentPos + size
		chunks[i] = data[start:end]

		currentPos += size
	}

	for i, chunk := range chunks {
		wg.Add(1)
		go func(chunkIndex int, currentChunk []int) {
			defer wg.Done()

			max := maximum(currentChunk)
			chunksMax[chunkIndex] = max
		}(i, chunk)
	}

	wg.Wait()
	return maximum(chunksMax)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	startOne := time.Now()
	maxOne := maximum(data)
	elapsedOne := time.Since(startOne).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxOne, elapsedOne)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	startPar := time.Now()
	maxPar := maxChunks(data)
	elapsedPar := time.Since(startPar).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxPar, elapsedPar)
}
