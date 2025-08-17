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
	if size <= 0 {
		return []int{}
	}
	
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Intn(1000000) + 1 // Генерируем положительные числа от 1 до 1000000
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	
	max := data[0]
	for _, value := range data {
		if value > max {
			max = value
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	
	if len(data) == 1 {
		return data[0]
	}
	
	chunkSize := len(data) / CHUNKS
	maxValues := make([]int, CHUNKS)
	
	var wg sync.WaitGroup
	
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		
		go func(chunkIndex int) {
			defer wg.Done()
			
			startIndex := chunkIndex * chunkSize
			endIndex := startIndex + chunkSize
			
			// Обрабатываем последний чанк, чтобы включить все оставшиеся элементы
			if chunkIndex == CHUNKS-1 {
				endIndex = len(data)
			}
			
			if startIndex >= len(data) {
				maxValues[chunkIndex] = 0
				return
			}
			
			// Находим максимум в текущем чанке
			chunkMax := data[startIndex]
			for j := startIndex; j < endIndex; j++ {
				if data[j] > chunkMax {
					chunkMax = data[j]
				}
			}
			
			maxValues[chunkIndex] = chunkMax
		}(i)
	}
	
	wg.Wait()
	
	// Находим максимум среди всех чанков
	return maximum(maxValues)
}

func main() {
	// Инициализируем генератор случайных чисел
	rand.Seed(time.Now().UnixNano())
	
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)
	
	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startTime).Microseconds()
	
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxSingle, elapsedSingle)
	
	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startTime = time.Now()
	maxMulti := maxChunks(data)
	elapsedMulti := time.Since(startTime).Microseconds()
	
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxMulti, elapsedMulti)
	
	// Проверяем корректность результатов
	if maxSingle == maxMulti {
		fmt.Printf("Результаты совпадают! Ускорение: %.2fx\n", float64(elapsedSingle)/float64(elapsedMulti))
	} else {
		fmt.Println("Ошибка: результаты не совпадают!")
	}
}
