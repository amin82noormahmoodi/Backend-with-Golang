package main

import "fmt"

func main() {
	// ==============================
	// 1. IF / ELSE
	// ==============================
	num := 10

	if num > 0 {
		fmt.Println("num is positive")
	} else if num < 0 {
		fmt.Println("num is negative")
	} else {
		fmt.Println("num is zero")
	}

	// You can also initialize a variable inside the if condition:
	if x := 5; x%2 == 0 {
		fmt.Println("x is even")
	} else {
		fmt.Println("x is odd")
	}
	// Note: the variable x only exists inside this if/else block.

	// ==============================
	// 2. SWITCH / CASE
	// ==============================
	day := "Friday"

	switch day {
	case "Monday":
		fmt.Println("Start of the week")
	case "Friday":
		fmt.Println("Almost weekend")
	case "Saturday", "Sunday": // multiple matches
		fmt.Println("Weekend!")
	default:
		fmt.Println("Midweek days")
	}

	// You can also use switch without a specific value (similar to multiple ifs)
	age := 20
	switch {
	case age < 13:
		fmt.Println("Child")
	case age < 20:
		fmt.Println("Teenager")
	case age < 65:
		fmt.Println("Adult")
	default:
		fmt.Println("Senior")
	}

	// ==============================
	// 3. LOOPS (FOR)
	// ==============================
	// Go only has one loop keyword: "for"

	// Simple loop
	for i := 1; i <= 5; i++ {
		fmt.Println("i =", i)
	}

	// While-like loop (no init or post statement)
	j := 0
	for j < 3 {
		fmt.Println("j =", j)
		j++
	}

	// Infinite loop (be careful)
	counter := 0
	for {
		if counter == 3 {
			fmt.Println("Breaking the infinite loop")
			break
		}
		fmt.Println("counter =", counter)
		counter++
	}

	// Using "continue" to skip an iteration
	for k := 1; k <= 5; k++ {
		if k == 3 {
			continue // skip 3
		}
		fmt.Println("k =", k)
	}
}