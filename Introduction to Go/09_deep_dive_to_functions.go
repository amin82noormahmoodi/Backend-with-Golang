// 📘 Topic: Advanced Functions in Go
// -------------------------------------------
// This program demonstrates three advanced concepts in Golang:
// 1. Anonymous functions
// 2. Defer statement
// 3. Higher-order functions
//
// It explains each concept with examples and prints the output to the console.

package main

import (
	"fmt"
)

// --- Example 3: Higher-order functions ---
// A function that takes another function as input or returns a function
func applyFunction(f func(int) int, num int) int {
	return f(num)
}

func square(n int) int {
	return n * n
}

func cube(n int) int {
	return n * n * n
}

// A function that returns a function based on input
func getMathFunction(operation string) func(int, int) int {
	switch operation {
	case "multiply":
		return func(a, b int) int {
			return a * b
		}
	default:
		return func(a, b int) int {
			return a + b
		}
	}
}

func main() {
	// ---- Example 1: Anonymous Functions ----
	fmt.Println("Example 1: Anonymous Functions")

	// Simple anonymous function executed immediately
	func() {
		fmt.Println("Anonymous Function")
	}()

	// Anonymous function with parameters
	func(a, b int) {
		fmt.Println("Sum of a + b:", a+b)
	}(3, 5)

	// Assign anonymous function to a variable and reuse it
	sum := func(a, b int) {
		fmt.Println("Sum:", a+b)
	}
	sum(10, 5)
	sum(100, 200)
	fmt.Println()

	// ---- Example 2: Defer Statement ----
	fmt.Println("Example 2: Defer Statement")

	// Simple defer
	defer fmt.Println("Executed at the end of main()")
	fmt.Println("Do something before defer...")

	// Multiple defer statements executed in LIFO order
	defer fmt.Println("Fourth defer")
	defer fmt.Println("Third defer")
	defer fmt.Println("Second defer")
	fmt.Println("First statement")
	fmt.Println()

	// ---- Example 3: Higher-Order Functions ----
	fmt.Println("Example 3: Higher-Order Functions")

	// Passing functions as arguments
	fmt.Println("Square of 5:", applyFunction(square, 5))
	fmt.Println("Cube of 5:", applyFunction(cube, 5))

	// Returning functions from a function
	multiply := getMathFunction("multiply")
	add := getMathFunction("add")
	fmt.Println("5 * 25 =", multiply(5, 25))
	fmt.Println("5 + 25 =", add(5, 25))
}