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
	// checking if size is positive number
	if size <= 0 {
		// returning nil slice if size is not positive
		return nil
	}
	// creating zero filfulled slice
	bigSlice := make([]int, size)
	// seed is based on timestamp
	seed := time.Now().UnixNano()
	// generator is based in seed
	rng := rand.New(rand.NewSource(seed))
	for i := range size {
		// adding generated number to slice
		bigSlice[i] = rng.Int()
	}
	// returning result
	return bigSlice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// function doesn't return error, so default returned integer should be zero (0)

	// checking if incoming slice is nil
	if data == nil {
		return 0
	}
	// checking if length of incoming slice is zero
	if len(data) == 0 {
		return 0
	}
	// after checking length we can define max number variable as first element of slice
	maximumValue := data[0]
	// comparing every element of slice with max nuber variable
	for _, num := range data {
		if num > maximumValue {
			maximumValue = num
		}
	}
	// returning max number value
	return maximumValue
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// function doesn't return error, so default returned integer should be zero (0)

	// checking if incoming slice is nil
	if data == nil {
		return 0
	}
	// checking if length of incoming slice is not zero
	if len(data) == 0 {
		return 0
	}
	// defining sync variables for using goroutines
	var wg sync.WaitGroup

	lengthOfData := len(data)
	maxValues := make([]int, CHUNKS)
	beginingOfChunk := 0
	endOfChunk := lengthOfData / CHUNKS
	chunkSize := endOfChunk
	for i := range CHUNKS {
		wg.Add(1)
		index := i
		go func(chunk []int) {
			defer wg.Done()
			maxValues[index] = maximum(chunk)
		}(data[beginingOfChunk:endOfChunk])

		beginingOfChunk = endOfChunk + 1
		endOfChunk += chunkSize

		if i == CHUNKS-2 {
			endOfChunk = lengthOfData
		}
	}

	wg.Wait()
	maximumValue := maximum(maxValues)
	return maximumValue
}

func main() {
	// generating SIZE integer numbers
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	randomElements := generateRandomElements(SIZE)
	// calculating max number without goroutines
	fmt.Println("Ищем максимальное значение в один поток")
	// start time
	start := time.Now()
	max := maximum(randomElements)
	// elapsed variable for comparing total time
	elapsed := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
	// calculating max number with goroutines
	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// start time
	start = time.Now()
	max = maxChunks(randomElements)
	// elapsed variable for comparing total time
	elapsed = time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
}
