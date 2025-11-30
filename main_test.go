package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {

	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("expected empty slice, got %d", len(data))
	}

	n := 100
	data = generateRandomElements(n)
	if len(data) != n {
		t.Errorf("expected %d elements, got %d", n, len(data))
	}
}

func TestMaximum(t *testing.T) {

	if maximum([]int{}) != 0 {
		t.Error("maximum([]) should return 0")
	}

	if maximum([]int{42}) != 42 {
		t.Error("maximum([42]) should return 42")
	}

	data := []int{1, 50, 3, 17, 999, 12}
	if maximum(data) != 999 {
		t.Errorf("expected 999, got %d", maximum(data))
	}
}
