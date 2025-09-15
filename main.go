package main

import (
	"fmt"
	"math/rand"
	"time"
	"sync"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	rand.Seed(time.Now().UnixNano())
	result := make([]int, size)
	for i:=0; i < size; i++ {
		result[i] = rand.Intn(100)
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0 
	}

	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}
// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	n := len(data)
	if n == 0 {
		return 0
	}

	chunkSize := (n + CHUNKS - 1) / CHUNKS

	var wg sync.WaitGroup
	maxima := make([]int, CHUNKS)
	parts := 0

	for start := 0; start < n; start += chunkSize {
		end := start + chunkSize
		if end > n {
			end = n
		}
		part := data[start:end]
		idx := parts
		parts++

		wg.Add(1)
		go func(p []int, i int) {
			defer wg.Done()
			m := p[0]
			for _, v := range p[1:] {
				if v > m {
					m = v
				}
			}
			maxima[i] = m
		}(part, idx)
	}

	wg.Wait()

	res := maxima[0]
	for i := 1; i < parts; i++ {
		if maxima[i] > res {
			res = maxima[i]
		}
	}
	return res
}


func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	
		rand.Seed(time.Now().UnixNano())
		data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	
		start := time.Now()
		max := maximum(data)
		elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)

		start = time.Now()
		max = maxChunks(data)
		elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
