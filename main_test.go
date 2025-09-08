package main

// Пишите тесты в этом файле

import (
	"testing"
)

func TestGenerateRandomElement(t *testing.T) {
	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("Len needed to be zero, but it is %d", len(data))
	}

	data = generateRandomElements(100)
	if len(data) != 100 {
		t.Errorf("expecting 5, but get %d", len(data))
	}

	for _, v := range data {
		if v <= 0 {
			t.Errorf("expecting more than zero, but get %d", v)
		}
	}
}

func TestMAximum(t *testing.T) {
	if maximum([]int{}) != 0 {
		t.Errorf("expecting 0")
	}
	if maximum([]int{42}) != 42 {
		t.Errorf("expecting 42, but get %d", maximum([]int{42}))
	}
	data := []int{10, 531, 3, 9, 2123}
	expected := 2123
	if maximum(data) != expected {
		t.Errorf("expected %d, get %d", expected, maximum(data))
	}

}
