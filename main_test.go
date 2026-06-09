package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// testing generateRandomElements() function
func TestGenerateRandomElements(t *testing.T) {
	// special struct with test data with not positive ineger number
	nilExpectedTests := []struct {
		description string
		number      int
	}{
		{"нулевой аргумент", 0},
		{"отрицательный элемент", -1},
	}
	// special struct with test data with positive integer number
	lenghtSliceTests := []struct {
		description   string
		number        int
		lenghtOfSlice int
	}{
		{"два элемента", 2, 2},
		{"сто элементов", 100, 100},
		{"тысяча элементов", 1000, 1000},
	}
	// waiting nil slice as result when argument is not positive number
	for _, test := range nilExpectedTests {
		result := generateRandomElements(test.number)
		require.Nil(t, result, test.description)
	}
	// comparing length of returned slice
	for _, test := range lenghtSliceTests {
		result := generateRandomElements(test.number)
		require.Len(t, result, test.lenghtOfSlice, test.description)
	}
}

// testing maximum() function
func TestMaximum(t *testing.T) {
	// special struct with test data
	tests := []struct {
		description string
		values      []int
		maximum     int
	}{
		{"nil слайс", nil, 0},
		{"слайс с нулевым количеством элементов", []int{}, 0},
		{"слайс с одним нулевым элементом", []int{0}, 0},
		{"слайс с одним положительным элементом", []int{667}, 667},
		{"слайс с одним отрицательным элементом", []int{-1001}, -1001},
		{"слайс с несколькими одинаковыми положительными элементами", []int{6, 6, 6, 6}, 6},
		{"слайс с несколькими отрицательными элементами", []int{-8, -8, -8, -8}, -8},
		{"слайс с несколькими нулями", []int{0, 0, 0, 0, 0}, 0},
		{"слайс с разными положительных числами", []int{2, 9, 57, 476, 991, 76}, 991},
		{"слайс с разными отрицательными числами", []int{-2, -9, -57, -476, -991, -76}, -2},
		{"слайс с разными положительными и отрицательными числами", []int{-2, 9, 0, -57, 476, -991, 76}, 476},
	}
	// testing function with test data
	for _, test := range tests {
		result := maximum(test.values)
		require.Equal(t, result, test.maximum, test.description)
	}
}
