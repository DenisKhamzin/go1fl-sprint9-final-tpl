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
	// creating empty slice
	bigSlice := make([]int, size)
	// seed is based on timestamp
	seed := rand.NewSource(time.Now().Unix())
	for i := range size {
		// adding generated number to slice
		bigSlice[i] = int(seed.Int63())
	}
	// returning result
	return bigSlice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// function doesn't returning error, so default returned integer should be zero (0)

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
	// function doesn't returning error, so default returned integer should be zero (0)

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
	var mu sync.Mutex
	// slice of max values for every chunk
	maxValues := []int{}
	// defining special variable for dividing incoming slice using its indexes, variable contains end indexes for every chunk
	borders := []int{}
	// adding every end of chunk (index of slice)
	for i := len(data)/CHUNKS - 1; i < len(data); {
		borders = append(borders, i)
		// next adding to borders end of chunk
		i += len(data) / CHUNKS
	}
	// defining index (start of first chunk)
	start := 0
	for _, i := range borders {
		// adding goroutine to WaitGroup variable
		wg.Add(1)
		// chunk for current goroutine
		CHUNK := data[start:i]
		// defining anonimous function and calling it with current CHUNK as argument
		go func(chunk []int) {
			// closing goroutine
			defer wg.Done()
			// using maximum() function for calculating max value of current CHUNK
			max := maximum(chunk)
			// lock mutex for adding valur to maxValues variable
			mu.Lock()
			maxValues = append(maxValues, max)
			// unlock mutex
			mu.Unlock()
		}(CHUNK)
		// beginning index of next chunk
		start = i + 1
	}
	// waiting for finish of every goroutine
	wg.Wait()
	// calculating maximum value of maximumValues slice
	maximumValue := maximum(maxValues)
	// returning max number variable
	return maximumValue
}

func main() {
	// generating SIZE integer numbers
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	start := time.Now()

	randomElements := generateRandomElements(SIZE)

	elapsed := time.Since(start)

	fmt.Printf("Время генерации %d ms\n", elapsed.Milliseconds())

	// calculating max number without goroutines
	fmt.Println("Ищем максимальное значение в один поток")
	// start time
	start = time.Now()
	max := maximum(randomElements)
	// elapsed variable for comparing total time
	elapsed = time.Since(start)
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
