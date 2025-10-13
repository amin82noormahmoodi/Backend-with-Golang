// -------------------------------------------------------------
// 📘 Theoretical Explanation: Mutex in Go
// -------------------------------------------------------------
// In concurrent programming, a *Race Condition* occurs when multiple
// goroutines attempt to access and modify a shared variable simultaneously.
// This can lead to unpredictable results since each goroutine might read,
// modify, and write the variable at different times.
//
// A *Mutex* (short for "Mutual Exclusion") is used to prevent such issues.
// It ensures that only one goroutine can access a critical section of code
// at a time. Go provides the `sync.Mutex` type for this purpose.
//
// The Mutex has two main methods:
//   - Lock():   Prevents other goroutines from entering the locked section.
//   - Unlock(): Releases the lock, allowing other goroutines to continue.
//
// Basic usage pattern:
//   mu.Lock()
//   // critical section (only one goroutine executes here)
//   mu.Unlock()
//
// Using Mutex prevents data corruption and ensures synchronization.
// However, improper use (like forgetting to Unlock) can lead to deadlocks.
//
// -------------------------------------------------------------
// 🧠 Example Overview:
// In this code, we start multiple goroutines that all try to increment
// the same variable. Without a Mutex, this causes a race condition.
// With a Mutex, we safely increment the shared variable.
//
// -------------------------------------------------------------

package main

import (
	"fmt"
	"sync"
)

// Example function demonstrating race condition prevention using Mutex
func main() {
	// Shared variable among goroutines
	raceVariable := 0

	// WaitGroup to wait for all goroutines to finish
	var wg sync.WaitGroup

	// Mutex for synchronizing access to raceVariable
	var mu sync.Mutex

	// Launch 1000 concurrent goroutines
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// Lock before modifying shared data
			mu.Lock()
			raceVariable += 1
			mu.Unlock() // Unlock so other goroutines can proceed
		}()
	}

	// Wait until all goroutines complete
	wg.Wait()

	// Output the result (should always be 1000)
	fmt.Println("Final value of raceVariable:", raceVariable)
}

// -------------------------------------------------------------
// ✅ Output Example:
// Final value of raceVariable: 1000
//
// Without using Mutex, the output would be inconsistent (e.g., 982, 993, etc.).
// -------------------------------------------------------------