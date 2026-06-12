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
	// variable of length of incoming slice
	lengthOfData := len(data)
	// slice variable for maximum results
	maxValues := make([]int, CHUNKS)
	// variables for limits of every chunk, assigned values are limits of first chunk
	beginingOfChunk := 0
	endOfChunk := lengthOfData / CHUNKS
	// size of chunk variable
	chunkSize := endOfChunk
	for index := range CHUNKS {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			// changing value of maxValues by its index
			maxValues[index] = maximum(chunk)
		}(data[beginingOfChunk:endOfChunk]) // argument for anonimous function is a slice of incoming data
		// calculating limits of next chunk
		beginingOfChunk = endOfChunk + 1
		endOfChunk += chunkSize
		// limits of the last chunk must be end of incoming data.
		// In case if ( lengthOfData % CHUNKS != 0 ) the last chunk might be bigger than others
		if index == CHUNKS-2 {
			endOfChunk = lengthOfData
		}
	}
	// waiting of end of every goroutine
	wg.Wait()
	// returning maximum value of maxValues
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
