// Go Memory: escape analysis and garbage collection
// ------------------------------------------------
// Purpose:
// This single-file example (main.go) demonstrates how Go uses
// stack vs heap, how escape analysis decides where a value is
// allocated, and how the garbage collector (GC) behaves.
//
// The file contains runnable examples plus detailed English comments
// explaining the concepts. At the bottom there are commands you can
// run to inspect compiler escape-analysis decisions and runtime
// memory statistics.
//
// How to run:
// 1. Save this file as main.go
// 2. To see escape analysis decisions from the compiler:
//      go build -gcflags='-m=3' ./main.go
//    (The compiler will print messages about which variables "escape".)
// 3. To run the program:
//      go run ./main.go
// 4. Optional: force garbage collection or inspect memstats with different probes.
//
// Notes about style: comments and explanations are in English as requested.

package main

import (
    "fmt"
    "runtime"
    "runtime/debug"
    "time"
)

// Example 1: simple escape vs non-escape
// -------------------------------------
// intPointer returns the address of a local variable. That local
// variable must outlive the function, so the compiler's escape
// analysis must allocate it on the heap. You will see a compiler
// diagnostic saying "local1 escapes to heap" when you build with
// -gcflags='-m=3'.
func intPointer() *int {
    local1 := 1
    return &local1
}

// intValue returns the value (not an address). The compiler may
// keep this on the stack because nothing outside the function can
// reference it.
func intValue() int {
    local2 := 2
    return local2
}

// Example 2: slice growth and heap allocation
// -------------------------------------------
// Appending to a slice can cause heap allocations depending on size;
// also returning a slice header that points to an underlying array
// that lives beyond the function forces the array to escape.
func makeSliceEscape(n int) []int {
    s := make([]int, 0, n)
    for i := 0; i < n; i++ {
        s = append(s, i)
    }
    // Returning s makes the underlying array reachable by the caller.
    // If the compiler cannot keep the array on the stack, it will allocate on the heap.
    return s
}

// Example 3: large temporary data that should be on heap
// ------------------------------------------------------
// If the data is large, Go will usually allocate on the heap even
// if it doesn't escape, because stack growth/copy would be expensive.
func allocateLarge(n int) []byte {
    // large make -> usually heap
    b := make([]byte, n)
    for i := range b {
        b[i] = byte(i % 256)
    }
    return b
}

// Example 4: finalizers and demonstrating GC behavior
// ---------------------------------------------------
// We'll create a small struct and set a finalizer to observe when it's
// collected. Finalizers are not guaranteed to run immediately, but they
// show an interaction point with the runtime GC.

type holder struct {
    id int
    data []byte
}

func newHolder(id int, size int) *holder {
    h := &holder{id: id, data: make([]byte, size)}
    // Set a finalizer that prints when the object is collected.
    runtime.SetFinalizer(h, func(h *holder) {
        fmt.Printf("finalizer: holder %d collected (data len=%d)\n", h.id, len(h.data))
    })
    return h
}

// printMem prints a subset of runtime memstats to show allocations
func printMem(prefix string) {
    var ms runtime.MemStats
    runtime.ReadMemStats(&ms)
    fmt.Printf("%s: Alloc = %d KB, TotalAlloc = %d KB, Sys = %d KB, NumGC = %d\n",
        prefix, ms.Alloc/1024, ms.TotalAlloc/1024, ms.Sys/1024, ms.NumGC)
}

func main() {
    fmt.Println("--- Go memory: escape analysis and GC demo ---")

    // Show compiler escape details using `go build -gcflags='-m=3'`.
    // We cannot run the compiler here, but below are examples you should
    // run in your terminal to see escape analysis output.

    // 1) Simple escape example
    p := intPointer()
    v := intValue()
    // Use the returned pointer and value so compiler/runtime can't optimize away.
    fmt.Println("intPointer ->", *p)
    fmt.Println("intValue  ->", v)

    printMem("after int examples")

    // 2) Slice escaping
    small := makeSliceEscape(10)   // likely small and stays on heap or stack depending on analysis
    big := makeSliceEscape(1_000_000) // large: underlying array will be on heap
    fmt.Printf("len small=%d, len big=%d\n", len(small), len(big))
    printMem("after slices")

    // 3) Allocate a large buffer and then drop it
    buf := allocateLarge(10 * 1024 * 1024) // ~10 MB
    fmt.Printf("allocated buf len=%d\n", len(buf))
    printMem("after allocateLarge")

    // Drop reference to buf so it becomes garbage
    buf = nil

    // Force a garbage collection and show stats before/after
    fmt.Println("forcing GC...")
    printMem("before GC")
    runtime.GC() // force GC; note: this may pause the world briefly depending on runtime version
    // Wait a little to allow finalizers to run
    time.Sleep(500 * time.Millisecond)
    printMem("after GC")

    // 4) Finalizers demo
    h := newHolder(42, 5*1024*1024) // about 5 MB
    fmt.Println("created holder 42")
    printMem("after holder create")

    // Drop reference
    h = nil
    // Let the GC collect it. Finalizer should print when run.
    fmt.Println("dropping holder reference and forcing GC")
    runtime.GC()
    // Give finalizer time to run
    time.Sleep(1 * time.Second)

    // 5) Demonstrate runtime.KeepAlive usage
    // If you create a pointer into a large object and then the object is
    // otherwise no longer referenced, the GC may collect it. KeepAlive
    // tells the compiler/runtime to keep a reference alive until this point.
    large := make([]byte, 1024*1024)
    ptr := &large[0]
    // Use ptr in some cheap operation
    _ = *ptr
    // If we set large = nil now, the object might still be considered live
    // until here, but to be explicit we can call runtime.KeepAlive.
    large = nil
    runtime.KeepAlive(ptr) // ensures the object backing ptr isn't collected until this call

    fmt.Println("done demo")

    // Extra notes printed for the user about stack vs heap and compiler behavior.
    fmt.Println(`\nNotes (short):
- Escape analysis runs at compile time and tries to determine whether a variable
  can safely live on the stack. If a variable "escapes", the compiler allocates
  it on the heap and you will see a diagnostic when building with -gcflags.
- Returning the address of a local variable, storing it in a global, or
  making it reachable from a returned value typically causes escape.
- Large objects are often allocated on the heap because keeping them on the
  stack would be inefficient or require stack growth/copying.
- The GC reclaims heap memory that is no longer reachable. The runtime decides
  when to run GC based on allocation pressure and heuristics. Manual runtime.GC()
  calls force a garbage collection but are usually unnecessary.
- GC pauses exist but modern Go runtimes aim to minimize pause times. The pause
  characteristics depend on the Go version and GC implementation.
`)

    // Show current GC percentage tuning (debug)
    fmt.Printf("GC target percentage (GOGC) = %s\n", debug.GCSetting())
}

/*
Appendix: Helpful Terminal commands and what to look for
-------------------------------------------------------
1. See escape analysis output from the compiler:
   go build -gcflags='-m=3' ./main.go
   Look for lines containing "escapes to heap" and "moved to heap".

2. Inspect runtime memory stats while the program runs (example):
   - Run `go run main.go` and observe the printed Alloc / TotalAlloc / NumGC
     before and after forced GC calls.

3. Experiment:
   - Change sizes used in makeSliceEscape and allocateLarge to see when
     allocations move from stack to heap.
   - Remove runtime.GC() calls to see how the program's memory grows until
     the runtime decides to collect.

References (conceptual):
- Escape analysis: compiler decides where to allocate local values (stack vs heap).
- Garbage collector: finds unreachable heap objects and reclaims memory.
- Finalizers: special functions run when an object is about to be collected.

End of file.
*/