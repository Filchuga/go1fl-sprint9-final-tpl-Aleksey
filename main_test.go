package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Тест для generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		expectedLen int
	}{
		{"Размер 0 возвращает nil", 0, 0},
		{"Размер 10 возвращает слайс длинной 10", 10, 10},
		{"Размер 100 возвращает слайс длинной 100", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			if tt.size == 0 {
				require.Nil(t, result, "Ожидалось nil для слайса размером 0")
			}

			require.Len(t, result, tt.expectedLen)
		})
	}
}

// Тест для maximum
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Пустой слайс возвращает 0", []int{}, 0},
		{"Одно занчение слайса возвращает само себя", []int{42}, 42},
		{"Нормальный слайс возвращает наибольшее значение", []int{1, 5, 3, 9, 2}, 9},
		{"Все значения слайса одинаковые, возвращает это значение", []int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			assert.Equal(t, tt.expected, result, "For input %v, expected %d, got %d", tt.input, tt.expected, result)
		})
	}
}

// Тест для maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Пустой слайс возвращает 0", []int{}, 0},
		{"Одно занчение слайса возвращает само себя", []int{42}, 42},
		{"Нормальные значения слайса", []int{10, 20, 30, 15, 25, 35, 5, 40}, 40},
		{"Все значения слайса одинаковые", []int{7, 7, 7, 7, 7, 7, 7, 7}, 7},
		{"Большой слайс", append([]int{0, 0, 999}, make([]int, 97)...), 999},
		{"Длина слайса не делится на CHUNKS", []int{5, 10, 8}, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.input)
			assert.Equal(t, tt.expected, result, "For input %v, expected %d, got %d", tt.input, tt.expected, result)
		})
	}
}
