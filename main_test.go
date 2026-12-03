package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Empty slice", 0, 0},
		{"Negative size", -5, 0},
		{"Single element", 1, 1},
		{"Multiple elements", 100, 100},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := generateRandomElements(tc.size)

			if len(data) != tc.expected {
				t.Errorf("generateRandomElements(%d) = %d; want %d", tc.size, len(data), tc.expected)
			}

			for i, value := range data {
				if value <= 0 {
					t.Errorf("generateRandomElements(%d): element at index %d is %d, want a positive number",
						tc.size, i, value)
					break
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Nil slice", nil, 0},
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Single negative element", []int{-42}, -42},
		{"One negative", []int{-1, 5, 3}, 5},
		{"Positive numbers", []int{1, 5, 3, 9, 2}, 9},
		{"Max at the beginning", []int{7, 1, 2, 3}, 7},
		{"Max at the end", []int{1, 2, 3, 7}, 7},
		{"Only negative numbers", []int{-5, -1, -3}, -1},
		{"All same", []int{7, 7, 7}, 7},
		{"Zeros", []int{0, 0, 0}, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := maximum(tc.data)
			if data != tc.expected {
				t.Errorf("maximum(%v) = %d; want %d", tc.data, data, tc.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Nil slice", nil, 0},
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Single negative element", []int{-42}, -42},
		{"One negative", []int{-1, 5, 3}, 5},
		{"Small slice", []int{1, 5, 3, 9, 2, 8, 4, 6}, 9},
		{"All same", []int{7, 7, 7, 7, 7, 7, 7, 7}, 7},
		{"Large values", []int{100, 200, 300, 400, 500, 600, 700, 800}, 800},
		{"Max in the first chunk", []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 100},
		{"Max in the last chunk", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 100}, 100},
		{"Only negative numbers", []int{-5, -1, -3, -7, -2, -9, -4, -8, -6}, -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := maxChunks(tc.data)
			if data != tc.expected {
				t.Errorf("maxChunks(%v) = %d; want %d", tc.data, data, tc.expected)
			}
		})
	}
}
