// 📘 MAP in Go
// A map is a built-in data structure that maps keys to values.
// Each key in a map must be unique, but values can be duplicated.
// Think of it like a real-world dictionary:
//    - The word is the KEY
//    - The definition (meaning) is the VALUE
//
// 🧠 Key Points:
// 1. Keys must be of a comparable type (can use == and !=).
//    So slices, functions, and other maps CANNOT be used as keys.
// 2. Maps in Go are unordered — printing them may show different orders each time.
// 3. A map’s zero value is `nil`. You must initialize it using `make()` or a map literal before use.
// 4. Common operations include: insert, update, delete, lookup, and iteration.
//
// 🧩 Syntax:
// var m map[KeyType]ValueType

// Example: Working with Maps in Go
// A map maps keys to values. Keys must be unique, but values can repeat.
// Think of it like a dictionary — where the word is the key and its meaning is the value.

package main

import (
	"fmt"
)

func main() {
	// ===============================
	// 1. Declaring a map (uninitialized)
	// ===============================
	var players map[string]int
	fmt.Println("Is map nil? →", players == nil) // true

	// Uncommenting the line below will cause a runtime error,
	// because the map has not been initialized yet.
	// players["Ronaldo"] = 7 // ❌ panic: assignment to entry in nil map

	// ===============================
	// 2. Initializing a map using make()
	// ===============================
	players = make(map[string]int)
	fmt.Println("Initialized map:", players) // map[]

	// ===============================
	// 3. Adding elements to the map
	// ===============================
	players["Ronaldo"] = 7
	players["Messi"] = 10
	players["Neymar"] = 11
	fmt.Println("Players map:", players)

	// ===============================
	// 4. Getting a value by key
	// ===============================
	fmt.Println("Neymar's shirt number:", players["Neymar"])

	// If the key doesn’t exist, Go returns the zero value for the value type
	fmt.Println("Shakespeare's shirt number (not found):", players["Shakespeare"]) // 0

	// ===============================
	// 5. Checking if a key exists
	// ===============================
	value, exists := players["Messi"]
	fmt.Printf("Key: %s, Value: %d, Exists: %v\n", "Messi", value, exists)

	value, exists = players["Shakespeare"]
	fmt.Printf("Key: %s, Value: %d, Exists: %v\n", "Shakespeare", value, exists)

	// ===============================
	// 6. Updating a value
	// ===============================
	players["Neymar"] = 10
	fmt.Println("After updating Neymar's number:", players)

	// ===============================
	// 7. Deleting a key
	// ===============================
	delete(players, "Ronaldo")
	fmt.Println("After deleting Ronaldo:", players)

	// Deleting a non-existent key does nothing
	delete(players, "Unknown")
	fmt.Println("After trying to delete 'Unknown':", players)

	// ===============================
	// 8. Iterating over a map
	// ===============================
	fmt.Println("\nIterating over map:")
	for key, value := range players {
		fmt.Printf("Key: %v, Value: %v\n", key, value)
	}

	// ===============================
	// 9. Deleting all keys using range
	// ===============================
	for key := range players {
		delete(players, key)
	}
	fmt.Println("After clearing the map:", players)
}