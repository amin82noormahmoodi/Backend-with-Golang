package main

import "fmt"

func main() {
	// ==============================
	// 1. Array Definition in Go
	// ==============================
	fmt.Println("1. Array Definition in Go")

	// A simple array of 5 integers
	var numbers [5]int
	numbers[0] = 10
	numbers[1] = 20
	numbers[2] = 30
	numbers[3] = 40
	numbers[4] = 50

	fmt.Println("Numbers array:", numbers)

	// Array declaration with initialization
	names := [3]string{"Alice", "Bob", "Charlie"}
	fmt.Println("Names array:", names)

	// Using ... to let Go determine the array size
	fruits := [...]string{"Apple", "Banana", "Cherry"}
	fmt.Println("Fruits array:", fruits)

	// Accessing elements
	fmt.Println("First fruit:", fruits[0])
	fmt.Println("Last fruit:", fruits[len(fruits)-1])

	// ==============================
	// 2. Multi-Dimensional Arrays
	// ==============================
	fmt.Println("\n2. Multi-Dimensional Arrays")

	// 2x3 integer array
	var matrix [2][3]int
	matrix[0][0] = 1
	matrix[0][1] = 2
	matrix[0][2] = 3
	matrix[1][0] = 4
	matrix[1][1] = 5
	matrix[1][2] = 6

	fmt.Println("Matrix 2x3:", matrix)

	// Multi-dimensional array with initialization
	board := [3][3]string{
		{"X", "O", "X"},
		{"O", "X", "O"},
		{"X", "O", "X"},
	}
	fmt.Println("Tic-Tac-Toe Board:")
	for i := 0; i < 3; i++ {
		fmt.Println(board[i])
	}

	// Accessing elements in multi-dimensional arrays
	fmt.Println("Element at row 1, column 2:", board[0][1])
}