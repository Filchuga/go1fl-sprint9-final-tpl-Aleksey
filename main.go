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
		return []int{}
	}

	result := make([]int, size)
	for i := 0; i < size; i++ {
		result[i] = rand.Intn(100)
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
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	chunksMax := make([]int, CHUNKS)
	chunksSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(chunksIndex int) {
			defer wg.Done()
			start := chunksIndex * chunksSize
			end := start + chunksSize
			if chunksIndex == CHUNKS-1 {
				end = len(data)
			}
			chunk := data[start:end]
			max := maximum(chunk)

			mu.Lock()
			defer mu.Unlock()
			chunksMax[chunksIndex] = max
		}(i)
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
