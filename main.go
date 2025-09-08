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
	if size <= 0 {
		return []int{}
	}
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = rand.Int()
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	maxi := data[0]
	for i := 0; i < len(data); i++ {
		if data[i] > maxi {
			maxi = data[i]
		}
	}
	return maxi

}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь

	if len(data) == 0 {
		return 0
	}
	var wg sync.WaitGroup
	sliceEight := make([]int, CHUNKS)

	step := len(data) / CHUNKS
	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		nach := i * step
		kon := nach + step
		if i == CHUNKS-1 {
			kon = len(data)
		}

		go func(ind, n, k int) {
			defer wg.Done()
			ma := data[n]
			for _, v := range data[n:k] {
				if v > ma {
					ma = v
				}
			}

			sliceEight[ind] = ma

		}(i, nach, kon)

	}
	wg.Wait()

	maxi := sliceEight[0]
	for _, v := range sliceEight {
		if v > maxi {
			maxi = v
		}
	}
	return maxi

}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
