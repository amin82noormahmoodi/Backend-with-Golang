// 📘 Topic: String Formatting in Go
// -------------------------------------------
// English Explanation:
// This program demonstrates how to format and print strings in Go using fmt package.
// It covers Printf, Sprintf, and Fprintf for output formatting, and Fscanf for reading
// formatted input. It also shows examples of various format verbs like %d, %s, %x, %b, etc.

package main

import (
	"fmt"
	"os"
)

func main() {
	// ---- Example 1: Using fmt.Printf() ----
	// Prints formatted output directly to console
	fmt.Println("Example 1: fmt.Printf()")
	name := "Amin"
	age := 27
	fmt.Printf("My name is %s and I am %d years old.\n\n", name, age)

	// ---- Example 2: Using fmt.Sprintf() ----
	// Builds a formatted string and stores it in a variable
	fmt.Println("Example 2: fmt.Sprintf()")
	score := 95
	result := fmt.Sprintf("Your exam score is %d out of 100.", score)
	fmt.Println(result)
	fmt.Println()

	// ---- Example 3: Using fmt.Fprintf() ----
	// Writes formatted output to a writer (for example os.Stdout)
	fmt.Println("Example 3: fmt.Fprintf()")
	fmt.Fprintf(os.Stdout, "This text is written to os.Stdout using Fprintf.\n\n")

	// ---- Example 4: Using fmt.Fscanf() ----
	// Reads formatted input from user
	fmt.Println("Example 4: fmt.Fscanf()")
	fmt.Print("Enter a number: ")
	var inputNumber int
	fmt.Fscanf(os.Stdin, "%d", &inputNumber)
	fmt.Printf("You entered: %d\n\n", inputNumber)

	// ---- Example 5: Demonstrating format verbs ----
	fmt.Println("Example 5: Format Verbs in action:")
	num := 33
	boolean := true
	char := 'A'
	text := "Hello"

	fmt.Printf("%%v -> %v (default format)\n", num)
	fmt.Printf("%%d -> %d (decimal integer)\n", num)
	fmt.Printf("%%b -> %b (binary)\n", num)
	fmt.Printf("%%o -> %o (octal)\n", num)
	fmt.Printf("%%x -> %x (hex lowercase)\n", num)
	fmt.Printf("%%X -> %X (hex uppercase)\n", num)
	fmt.Printf("%%t -> %t (boolean)\n", boolean)
	fmt.Printf("%%c -> %c (character)\n", char)
	fmt.Printf("%%s -> %s (string)\n", text)
	fmt.Printf("%%q -> %q (quoted string)\n", text)
	fmt.Printf("%%p -> %p (memory address of variable)\n", &num)
}