// waitgroup_demo.go
// --------------------------------------------------------------
// 📘 THEORY: WaitGroup in Go (from the sync package)
//
// 🧠 What is a WaitGroup?
// The `sync` package in Go provides several utilities for synchronization,
// and one of the most useful ones is `WaitGroup`.
// A WaitGroup is used to wait for multiple goroutines to finish executing.
//
// 🚫 The Problem:
// In Go, when you launch goroutines using the `go` keyword,
// the main function does not automatically wait for them to complete.
// As soon as the main goroutine finishes, the entire program terminates,
// even if other goroutines are still running.
// Using `time.Sleep()` to delay termination is not reliable or efficient,
// because goroutines may take more or less time to finish.
//
// ✅ The Solution: WaitGroup
// `WaitGroup` provides a structured way to wait for goroutines to finish.
//
// The WaitGroup has **three main methods**:
// 1. `Add(int)`: increases the WaitGroup counter by the given number,
//    representing the number of goroutines to wait for.
// 2. `Done()`: decreases the WaitGroup counter by one.
//    This is usually called at the end of a goroutine (commonly via `defer`).
// 3. `Wait()`: blocks execution until the counter reaches zero,
//    meaning all goroutines have completed.
//
// ⚙️ Typical Steps:
// 1. Create a WaitGroup variable (e.g., `var wg sync.WaitGroup`).
// 2. Before starting a goroutine, call `wg.Add(1)` to register it.
// 3. Inside each goroutine, call `defer wg.Done()` to mark completion.
// 4. In the main goroutine, call `wg.Wait()` to block until all are done.
//
// --------------------------------------------------------------

package main

import (
	"fmt"
	"sync"
	"time"
)

// Example 1: Without WaitGroup
// ----------------------------
// The main goroutine exits before the child goroutine completes,
// causing "Hello" to not print in time.
func exampleWithoutWaitGroup() {
	fmt.Println("---- Example 1: Without WaitGroup ----")

	go func() {
		time.Sleep(1 * time.Second)
		fmt.Println("Hello from goroutine!")
	}()

	fmt.Println("Finished (main exits too early)")
	time.Sleep(2 * time.Second) // Just to show the effect; not a good practice
}

// Example 2: With WaitGroup
// -------------------------
// The main goroutine waits for all goroutines to finish before exiting.
func exampleWithWaitGroup() {
	fmt.Println("\n---- Example 2: With WaitGroup ----")

	var wg sync.WaitGroup // Create a WaitGroup instance

	// Register one goroutine
	wg.Add(1)

	// Launch goroutine
	go func() {
		defer wg.Done() // Mark this goroutine as done when it finishes
		time.Sleep(1 * time.Second)
		fmt.Println("Hello from goroutine (with WaitGroup)!")
	}()

	wg.Wait() // Wait for all registered goroutines to finish
	fmt.Println("Finished (after all goroutines completed)")
}

func main() {
	exampleWithoutWaitGroup()
	exampleWithWaitGroup()
}