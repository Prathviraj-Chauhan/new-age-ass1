package main

import (
	"fmt"

	"example.com/go_assignment/mymath"
)

func main() {
	// Use simple functions
	a, b := 10, 3
	fmt.Printf("Add(%d, %d) = %d\n", a, b, mymath.Add(a, b))
	fmt.Printf("Multiply(%d, %d) = %d\n", a, b, mymath.Multiply(a, b))

	// Work with slices
	nums := []int{1, 2, 3, 4, 5, 6}
	fmt.Println("Sum:", mymath.Sum(nums))
	fmt.Println("Average:", mymath.Average(nums))
	fmt.Println("FilterEven:", mymath.FilterEven(nums))

	// Demonstrate multiple return values and error handling
	if q, err := mymath.Divide(a, b); err != nil {
		fmt.Println("Divide error:", err)
	} else {
		fmt.Println("Divide quotient:", q)
	}

	// Edge case: divide by zero
	if _, err := mymath.Divide(5, 0); err != nil {
		fmt.Println("Expected error for divide by zero:", err)
	}
}
