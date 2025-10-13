// -------------------------------------------------------------
// 📘 Theoretical Explanation: Atomic Operations in Go
// -------------------------------------------------------------
// The `sync/atomic` package in Go provides low-level atomic memory primitives
// for managing shared variables safely among multiple goroutines **without**
// using locks like `Mutex`.
//
// These operations are called *atomic* because they are executed as a single,
// indivisible step — meaning no other goroutine can interrupt or observe
// the operation in an incomplete state.
//
// -------------------------------------------------------------
// 🔹 Common Atomic Functions and Their Usage:
//
// ➤ AddInt64(&x, delta int64)
//     Atomically adds `delta` to the value of `x`.
//
// ➤ LoadInt64(&x int64) int64
//     Atomically reads the current value of `x`.
//
// ➤ StoreInt64(&x int64, val int64)
//     Atomically stores the value `val` into `x`.
//
// ➤ CompareAndSwapInt64(&x, old, new int64) bool
//     Atomically compares `x` with `old` and, if they are equal, swaps it with `new`.
//     Returns `true` if the swap was successful.
//
// ➤ AddUint32, AddUint64, LoadPointer, StorePointer
//     Similar atomic operations for unsigned integers and pointers.
//
// -------------------------------------------------------------
// 🧠 Why Use Atomic Operations?
//
// - Prevent *Race Conditions* when multiple goroutines modify shared variables.
// - Avoid overhead from locking mechanisms like Mutexes.
// - Enable lock-free programming for performance-critical or low-level systems.
//
// However, keep in mind:
// ⚠️ Atomic operations only support primitive data types (e.g., int, uint, pointers).
// They do NOT work directly with `structs` or `float` values.
//
// -------------------------------------------------------------
// 🧩 Example Overview:
//
// In this example, multiple goroutines safely increment a shared counter
// using `atomic.AddInt64`. Since the operation is atomic, there’s no race
// condition, and the final result will always be consistent.
//
// -------------------------------------------------------------

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var counter int64 // shared variable across goroutines
	var wg sync.WaitGroup

	// Start 1000 goroutines to increment counter concurrently
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Atomic increment (safe without using Mutex)
			atomic.AddInt64(&counter, 1)
		}()
	}

	// Wait for all goroutines to finish
	wg.Wait()

	// Atomically read the final value
	finalValue := atomic.LoadInt64(&counter)
	fmt.Println("✅ Final counter value:", finalValue)

	// -------------------------------------------------------------
	// 🧠 Demonstration of Compare-And-Swap (CAS)
	// -------------------------------------------------------------
	// Try to set counter = 2000 only if its current value is 1000
	swapped := atomic.CompareAndSwapInt64(&counter, 1000, 2000)

	if swapped {
		fmt.Println("🔄 CompareAndSwap successful! New counter value:", atomic.LoadInt64(&counter))
	} else {
		fmt.Println("❌ CompareAndSwap failed. Current counter value:", atomic.LoadInt64(&counter))
	}

	// -------------------------------------------------------------
	// 🧠 Demonstration of Atomic Store and Load
	// -------------------------------------------------------------
	atomic.StoreInt64(&counter, 500)
	fmt.Println("📦 Stored new value:", atomic.LoadInt64(&counter))

	// Small sleep to show timing difference (not necessary for atomicity)
	time.Sleep(100 * time.Millisecond)
	fmt.Println("🚀 Program finished successfully.")
}

// -------------------------------------------------------------
// ✅ Example Output:
// Final counter value: 1000
// CompareAndSwap successful! New counter value: 2000
// Stored new value: 500
// -------------------------------------------------------------