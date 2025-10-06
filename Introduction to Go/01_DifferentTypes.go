package main

import "fmt"

func main() {
	// 1. := (Short variable declaration)
	// This is used only inside functions. It declares and initializes a variable at the same time.
	a := 10        // Type is inferred as int
	b := 10.5      // Type is inferred as float64
	c := "Hello!"  // Type is inferred as string

	fmt.Println("a:", a, "| b:", b, "| c:", c)

	// 2. = (Assignment)
	// Used to assign a new value to an already declared variable.
	a = 20
	fmt.Println("New a:", a)

	// 3. Declaring variables with explicit types
	var x int32 = 100
	var y int64 = 1000000
	fmt.Println("x:", x, "| y:", y)

	// 4. rune and byte
	// rune is an alias for int32 and is used for Unicode characters.
	// byte is an alias for uint8 and is used for ASCII characters or raw data.
	var ch1 rune = 'آ'
	var ch2 byte = 'A'

	fmt.Println("rune (آ):", ch1, "| byte (A):", ch2)
	fmt.Printf("rune as char: %c | byte as char: %c\n", ch1, ch2)

	// 5. int vs int32
	// int can be 32 or 64 bits depending on the system architecture.
	var i int = 42
	var j int32 = 42
	// Different types must be explicitly converted before operations.
	fmt.Println("Convert int -> int32:", int32(i)+j)

	// 6. The ... (ellipsis)
	// The ellipsis can be used in arrays to let Go infer the length automatically.
	arr := [...]int{1, 2, 3, 4, 5}
	fmt.Println("Array with ...:", arr)

	// It can also be used to "unpack" slices when passing them to functions.
	nums := []int{1, 2, 3}
	printNumbers(nums...) // Unpacks slice elements into function arguments
}

func printNumbers(nums ...int) {
	fmt.Println("Numbers:", nums)
}