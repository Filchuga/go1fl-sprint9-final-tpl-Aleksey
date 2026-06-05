package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Тест для generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	t.Run("Проверка размера слайса равное 0", func(t *testing.T) {
		result := generateRandomElements(0)
		require.Empty(t, result, "Ожидалось получить пустой слайс при размере слайса 0")
	})

	t.Run("Создание слайса правильного размера", func(t *testing.T) {
		size := 10
		result := generateRandomElements(size)
		assert.Len(t, result, size, "Созданный слайс должен именть заданный размер")
	})

	t.Run("Генерация слайса случайного размера от 0 до 100", func(t *testing.T) {
		result := generateRandomElements(100)
		for _, v := range result {
			require.GreaterOrEqual(t, v, 0)
			require.Less(t, v, 100)
		}
	})
}

// Тест для maximum
func TestMaximum(t *testing.T) {
	t.Run("Пустой слайс возвращает 0", func(t *testing.T) {
		result := maximum([]int{})
		assert.Equal(t, 0, result, "Пустой слайс должен вернуть 0")
	})

	t.Run("Слайс с одним числом", func(t *testing.T) {
		result := maximum([]int{42})
		assert.Equal(t, 42, result, "Слайс с одним числом должен вернуть это же число")
	})

	t.Run("Проверка правильности выбора наибольшего числа", func(t *testing.T) {
		data := []int{1, 5, 3, 9, 2}
		result := maximum(data)
		assert.Equal(t, 9, result, "Должно вернутся наибольшего число")
	})

	t.Run("Все значения слайса одинаковые", func(t *testing.T) {
		data := []int{7, 7, 7}
		result := maximum(data)
		assert.Equal(t, 7, result, "Одинаковые значения слайса должны вернуть это же значение")
	})
}

// Тест для maxChunks
func TestMaxChunks(t *testing.T) {
	t.Run("Пустой слайс возвращает 0", func(t *testing.T) {
		result := maxChunks([]int{})
		assert.Equal(t, 0, result, "Пустой слайс должен вернуть 0")
	})

	t.Run("Слайс с одним числом", func(t *testing.T) {
		data := []int{42}
		result := maxChunks(data)
		assert.Equal(t, 42, result, "Слайс с одним числом должен вернуть это же число")
	})

	t.Run("Проверка правильности выбора наибольшего числа", func(t *testing.T) {
		testData := []int{10, 20, 30, 15, 25, 35, 5, 40}
		expected := maximum(testData)
		actual := maxChunks(testData)

		assert.Equal(t, expected, actual, "MaxChunks должен вернуть наибольшее число")
	})
}
