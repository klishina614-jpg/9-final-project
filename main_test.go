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
		{
			name:     "размер 0",
			size:     0,
			expected: 0,
		},
		{
			name:     "размер 1",
			size:     1,
			expected: 1,
		},
		{
			name:     "размер 100",
			size:     100,
			expected: 100,
		},
		{
			name:     "размер 1000",
			size:     1000,
			expected: 1000,
		},
		{
			name:     "отрицательный размер",
			size:     -5,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) вернул слайс длиной %d, ожидалось %d", tt.size, len(result), tt.expected)
			}

			// Проверяем, что все элементы положительные
			for i, val := range result {
				if val <= 0 {
					t.Errorf("generateRandomElements() вернул неположительное значение %d на индексе %d", val, i)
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
		{
			name:     "пустой слайс",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "один элемент",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "два элемента, первый больше",
			data:     []int{10, 5},
			expected: 10,
		},
		{
			name:     "два элемента, второй больше",
			data:     []int{5, 10},
			expected: 10,
		},
		{
			name:     "несколько элементов, максимум в начале",
			data:     []int{100, 50, 30, 20, 10},
			expected: 100,
		},
		{
			name:     "несколько элементов, максимум в конце",
			data:     []int{10, 20, 30, 50, 100},
			expected: 100,
		},
		{
			name:     "несколько элементов, максимум в середине",
			data:     []int{10, 20, 100, 30, 50},
			expected: 100,
		},
		{
			name:     "все элементы одинаковые",
			data:     []int{5, 5, 5, 5, 5},
			expected: 5,
		},
		{
			name:     "большой слайс",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 999, 11, 12, 13, 14, 15},
			expected: 999,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, result, tt.expected)
			}
		})
	}
}
