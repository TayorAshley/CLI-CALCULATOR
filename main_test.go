package main

import "testing"

func TestAdd(t *testing.T) {
	result := add(2, 3)
	expected := 5.0

	if result != expected {
		t.Errorf("add(2, 3) = %v; expected %v", result, expected)
	}
}
func TestSubtract(t *testing.T) {
	result := subtract(5, 3)
	expected := 2.0

	if result != expected {
		t.Errorf("subtract(5, 3) = %v; expected %v", result, expected)
	}
}
func TestMultiply(t *testing.T) {
	result := multiply(2, 3)
	expected := 6.0

	if result != expected {
		t.Errorf("multiply(2, 3) = %v; expected %v", result, expected)
	}
}
func TestDivide(t *testing.T) {
	result := divide(6, 3)
	expected := 2.0

	if result != expected {
		t.Errorf("divide(6, 3) = %v; expected %v", result, expected)
	}
}
func TestDivideByZero(t *testing.T) {
	result := divide(5, 0)
	expected := 0.0 // your divide function returns 0 on division by zero

	if result != expected {
		t.Errorf("divide(5, 0) = %v; expected %v", result, expected)
	}
}
