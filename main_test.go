package main

import (
	"fmt"
	"testing"
)

// Тесты для функции generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Размер 0", 0, 0},
		{"Размер 1", 1, 1},
		{"Размер 10", 10, 10},
		{"Размер 100", 100, 100},
		{"Отрицательный размер", -5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			
			if tt.size <= 0 {
				if len(result) != 0 {
					t.Errorf("Ожидался пустой слайс для размера %d, получен слайс длиной %d", tt.size, len(result))
				}
				return
			}
			
			if len(result) != tt.expected {
				t.Errorf("Ожидался слайс длиной %d, получен слайс длиной %d", tt.expected, len(result))
			}
			
			// Проверяем, что все числа положительные
			for i, num := range result {
				if num <= 0 {
					t.Errorf("Элемент %d имеет неположительное значение: %d", i, num)
				}
			}
		})
	}
}

// Тесты для функции maximum
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Пустой слайс", []int{}, 0},
		{"Один элемент", []int{42}, 42},
		{"Два элемента", []int{10, 20}, 20},
		{"Несколько элементов", []int{1, 5, 3, 9, 2}, 9},
		{"Отрицательные числа", []int{-5, -10, -3}, -3},
		{"Все одинаковые", []int{7, 7, 7, 7}, 7},
		{"Большие числа", []int{1000000, 999999, 1000001}, 1000001},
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

// Тесты для функции maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Пустой слайс", []int{}, 0},
		{"Один элемент", []int{42}, 42},
		{"Меньше CHUNKS элементов", []int{1, 2, 3, 4, 5, 6, 7}, 7},
		{"Ровно CHUNKS элементов", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"Больше CHUNKS элементов", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, 16},
		{"Большой слайс", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24}, 24},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.data, result, tt.expected)
			}
		})
	}
}

// Тест производительности для сравнения single-threaded и multi-threaded подходов
func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(100000)
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(100000)
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}

// Тест корректности результатов между single-threaded и multi-threaded подходами
func TestConsistency(t *testing.T) {
	sizes := []int{1, 10, 100, 1000, 10000}
	
	for _, size := range sizes {
		t.Run(fmt.Sprintf("Размер_%d", size), func(t *testing.T) {
			data := generateRandomElements(size)
			
			singleResult := maximum(data)
			multiResult := maxChunks(data)
			
			if singleResult != multiResult {
				t.Errorf("Несоответствие результатов для размера %d: single=%d, multi=%d", 
					size, singleResult, multiResult)
			}
		})
	}
}
