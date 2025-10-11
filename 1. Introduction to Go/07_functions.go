// functions_tutorial.go
// ------------------------------------------------------
// This program demonstrates how functions work in Go.
// It covers:
// 1. Basic functions
// 2. Multiple parameters and returns
// 3. Named return variables
// 4. Variadic functions
// 5. First-class functions
// 6. Function type definitions
// ------------------------------------------------------

package main

import (
	"fmt"
)

// 1️⃣ Basic Function Example
// This function takes one integer input and prints its square.
func squareNumber(num int) {
	fmt.Println("Square:", num*num)
}

// 2️⃣ Function with Multiple Parameters
func introduce(name string, age int) {
	fmt.Printf("My name is %s and I'm %d years old.\n", name, age)
}

// 3️⃣ Function Returning a Value
// It returns a greeting message for the given name.
func sayHello(name string) string {
	return "Hello, " + name + "!"
}

// 4️⃣ Function Returning Multiple Values
// It swaps two integers and returns them.
func swap(num1, num2 int) (int, int) {
	return num2, num1
}

// 5️⃣ Function with Named Return Variable
// This function counts the number of digits in an integer.
func countDigits(num int) (count int) {
	for num != 0 {
		num /= 10
		count++
	}
	return // returns count automatically
}

// 6️⃣ Variadic Function
// It accepts any number of integers and returns their sum.
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 7️⃣ Function as a First-Class Citizen
// You can assign functions to variables.
func firstClassExample() {
	printName := func(name string) string {
		return fmt.Sprintf("Your name is: %s", name)
	}
	fmt.Println(printName("Yuri Gagarin"))
}

// 8️⃣ Defining Function Type
// When you have many functions with the same signature, define a type.
type operationFunctionType = func(a, b int) int

func printResult(f operationFunctionType) {
	result := f(10, 20)
	fmt.Println("Result:", result)
}

func main() {
	fmt.Println("🔹 1. Basic Function Example")
	squareNumber(5)

	fmt.Println("\n🔹 2. Multiple Parameters")
	introduce("Alice", 30)

	fmt.Println("\n🔹 3. Returning a Value")
	message := sayHello("Gopher")
	fmt.Println(message)

	fmt.Println("\n🔹 4. Multiple Return Values")
	a, b := 5, 10
	a, b = swap(a, b)
	fmt.Printf("After swap → a: %d, b: %d\n", a, b)

	fmt.Println("\n🔹 5. Named Return Variable")
	fmt.Println("Digits in 12345:", countDigits(12345))

	fmt.Println("\n🔹 6. Variadic Function")
	fmt.Println("Sum of (1,2,3,4,5):", sum(1, 2, 3, 4, 5))
	fmt.Println("Sum of (100, 500):", sum(100, 500))

	fmt.Println("\n🔹 7. First-Class Function Example")
	firstClassExample()

	fmt.Println("\n🔹 8. Function Type Definition Example")
	var add operationFunctionType = func(a, b int) int { return a + b }
	var multiply operationFunctionType = func(a, b int) int { return a * b }
	var subtract operationFunctionType = func(a, b int) int { return a - b }

	printResult(add)
	printResult(multiply)
	printResult(subtract)
}