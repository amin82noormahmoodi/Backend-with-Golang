package main

import "fmt"

func main() {
	// ==============================
	// 1. Blank Identifier (_)
	// ==============================
	// The blank identifier "_" is used to ignore a value you don't need.
	fmt.Println("1. Blank Identifier")
	val, _ := getValues() // we only care about val, ignore the second return
	fmt.Println("val:", val)

	// ==============================
	// 2. Group Variables
	// ==============================
	// You can declare multiple variables together using var ()
	fmt.Println("\n2. Group Variables")
	var (
		name    string = "Alice"
		age     int    = 25
		country string = "Netherlands"
	)
	fmt.Println("Name:", name, "| Age:", age, "| Country:", country)

	// ==============================
	// 3. Shadow Variables
	// ==============================
	// Shadowing happens when a variable declared in an inner scope
	// has the same name as a variable in an outer scope.
	fmt.Println("\n3. Shadow Variables")
	num := 10
	fmt.Println("Outer num before block:", num)

	if true {
		num := 20 // shadows the outer 'num' inside this block
		fmt.Println("Inner num inside block:", num)
	}

	fmt.Println("Outer num after block:", num) // outer num is unchanged
}

// A function returning two values
func getValues() (int, int) {
	return 5, 10
}