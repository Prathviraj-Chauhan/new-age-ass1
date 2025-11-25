// Package mymath provides small, well-documented math helpers to demonstrate
// how to organize code into packages, define functions with parameters and
// return values (including multiple returns and errors), and export symbols.

package mymath

import (
	"errors"
)

// Add returns the sum of two integers.
func Add(a, b int) int {
	return a + b
}

// Multiply returns the product of two integers.
func Multiply(a, b int) int {
	return a * b
}

// Sum returns the sum of all integers in the slice.
func Sum(nums []int) int {
	total := 0
	for _, v := range nums {
		total += v
	}
	return total
}

// Average returns the average of the slice as float64.
// If the slice is empty it returns 0.0.
func Average(nums []int) float64 {
	if len(nums) == 0 {
		return 0.0
	}
	return float64(Sum(nums)) / float64(len(nums))
}

// FilterEven returns a new slice containing only the even numbers from the input.
// This demonstrates returning a slice (heap-allocated) and using append.
func FilterEven(nums []int) []int {
	evens := make([]int, 0, len(nums))
	for _, v := range nums {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	return evens
}

// Divide performs integer division and returns (quotient, error).
// If divisor is zero, it returns an error. Demonstrates multiple return values.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}
