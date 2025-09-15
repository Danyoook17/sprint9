package main

// Пишите тесты в этом файле
import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	// проверка на больше 0 
	got := generateRandomElements(0)
	if len(got) != 0 {
		t.Errorf("ожидался пустой слайс, но получили длину %d", len(got))
	}

	// проверяем на отрицательное число слайса 
	got = generateRandomElements(-5)
	if len(got) != 0 {
		t.Errorf("ожидался пустой слайс, но получили длину %d", len(got))
	}

	// Валидный размер 
	size := 5
	got = generateRandomElements(size)
	if len(got) != size {
		t.Errorf("ожидалась длина %d, но получили %d", size, len(got))
	}

	// проверяем диапазон значений
	for _, v := range got {
		if v < 0 || v >= 100 {
			t.Errorf("значение %d вне диапазона [0, 100)", v)
		}
	}
}

func TestMaximum(t *testing.T) {
	//проверка на наличие элементов 
	if maximum([]int{}) != 0 {
		t.Errorf("для пустого слайса ожидался 0")
	}

	// один если всего элемент 
	if maximum([]int{42}) != 42 {
		t.Errorf("ожидался 42, но получили другое")
	}

	// несколько элементов
	if maximum([]int{3, 7, 9, 2, 5}) != 9 {
		t.Errorf("ожидался 9, но получили другое")
	}

	// отрицательные числа
	if maximum([]int{-10, -5, -1, -7}) != -1 {
		t.Errorf("ожидался -1, но получили другое")
	}

	// одинаковые числа
	if maximum([]int{7, 7, 7}) != 7 {
		t.Errorf("ожидался 7, но получили другое")
	}
}