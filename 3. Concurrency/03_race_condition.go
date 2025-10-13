// race_condition_demo.go
// --------------------------------------------------------------
// 📘 Concept: Race Condition in Go
//
// 🧠 THEORETICAL EXPLANATION:
// A Race Condition occurs when two or more goroutines access and modify
// the same shared variable at the same time without proper synchronization.
//
// Each goroutine performs three basic steps:
// 1. Read the current value of the variable
// 2. Modify the value (e.g., add 1)
// 3. Write the new value back to memory
//
// If these operations overlap (i.e., two goroutines read before either writes),
// one update might overwrite another, causing incorrect or unpredictable results.
//
// 🔒 To fix this, Go provides synchronization mechanisms such as Mutex and Channel.
// A Mutex ensures that only one goroutine can access the shared data at a time.
//
// In this example:
// - The first function (`raceConditionExample`) demonstrates a race condition.
// - The second function (`mutexFixedExample`) fixes it using a Mutex.
//
// --------------------------------------------------------------

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("---- Race Condition Example ----")
	raceConditionExample()

	fmt.Println("\n---- Fixed with Mutex Example ----")
	mutexFixedExample()
}

// --------------------------------------------------------------
// 🧩 Example 1: Race Condition (No Synchronization)
// --------------------------------------------------------------
// In this function, multiple goroutines increment the same variable (`raceVariable`)
// simultaneously without synchronization. As a result, some increments are lost,
// and the final result is inconsistent.
func raceConditionExample() {
	raceVariable := 0

	for i := 0; i < 1000; i++ {
		go func() {
			// Multiple goroutines access raceVariable at the same time
			raceVariable += 1
		}()
	}

	// Wait a bit for all goroutines to finish
	time.Sleep(2 * time.Second)
	fmt.Println("Final value (expected 1000):", raceVariable)
}

// --------------------------------------------------------------
// 🧩 Example 2: Fixed Version (Using sync.Mutex)
// --------------------------------------------------------------
// In this version, we use a Mutex to synchronize access to `raceVariable`.
// Only one goroutine at a time can lock the Mutex and modify the variable,
// ensuring the final value is correct and consistent.
func mutexFixedExample() {
	var raceVariable int
	var mu sync.Mutex     // Mutex for synchronization
	var wg sync.WaitGroup // WaitGroup to wait for all goroutines

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			mu.Lock()         // Lock before modifying the shared variable
			raceVariable += 1 // Safe increment
			mu.Unlock()       // Unlock after modification
			wg.Done()
		}()
	}

	// Wait for all goroutines to finish
	wg.Wait()
	fmt.Println("Final value with Mutex (expected 1000):", raceVariable)
}