package main

import (
	"testing"
)

func TestGenerateRanomElements(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		expectedLen int
	}{
		{
			name:        "Положительный размер",
			size:        10,
			expectedLen: 10,
		},
		{
			name:        "Отрицательный размер",
			size:        -5,
			expectedLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expectedLen {
				t.Errorf("generateRandomElements(%d): ожидаемая длина %d, получена %d", tt.size, tt.expectedLen, len(result))
			}
			for _, val := range result {
				if val < 0 || val >= 1000 {
					t.Errorf("Элемент %d вне диапазона [0, 1000)", val)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Обычный случай",
			data: []int{3, 1, 4, 1, 5, 9, 2, 6},
			want: 9,
		},
		{
			name: "Один элемент",
			data: []int{42},
			want: 42,
		},
		{
			name: "Пустой слайс",
			data: []int{},
			want: 0,
		},
		{
			name: "Все одинаковые элементы",
			data: []int{5, 5, 5, 5},
			want: 5,
		},
		{
			name: "Отрицательные числа",
			data: []int{-5, -1, -10, -3},
			want: -1,
		},
		{
			name: "Максимум в начале",
			data: []int{100, 1, 2, 3},
			want: 100,
		},
		{
			name: "Максимум в конце",
			data: []int{1, 2, 3, 100},
			want: 100,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Большой слайс (делиться на 8)",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
			want: 16,
		},
		{
			name: "Маленький слайс (меньше 8 элементов)",
			data: []int{1, 5, 3, 9},
			want: 9,
		},
		{
			name: "Пустой слайс",
			data: []int{},
			want: 0,
		},
		{
			name: "Один элемент",
			data: []int{42},
			want: 42,
		},
		{
			name: "Слайс из 8 элементов",
			data: []int{8, 7, 6, 5, 4, 3, 2, 1},
			want: 8,
		},
		{
			name: "Не делиться нацело на 8",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
			want: 9,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %dd", tt.data, got, tt.want)
			}
		})
	}
}

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(100_000)

	b.Run("SingleThread", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			maximum(data)
		}
	})
	b.Run("MultiThread", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			maxChunks(data)
		}
	})
}
