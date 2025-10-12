/*
===========================================================
🔹 Topic: Understanding Goroutines in Go
===========================================================

-----------------------------------------------------------
1. Introduction
-----------------------------------------------------------
A **goroutine** in Go is a lightweight thread managed by the Go runtime.  
It allows functions or methods to run **concurrently** (at the same time) 
without blocking the main program flow. 

Goroutines are one of the most powerful features of Go’s concurrency model — 
they make it easy to perform multiple tasks independently and efficiently.

-----------------------------------------------------------
2. What Happens Behind the Scenes?
-----------------------------------------------------------
When you launch a goroutine using the `go` keyword, the Go runtime creates 
a lightweight execution context. These contexts are then managed by 
the **Go Scheduler**, which distributes them across multiple 
operating system threads.

- The **Go runtime** handles:
  - Memory allocation and garbage collection.
  - Management of goroutines.
  - Scheduling of concurrent tasks.

- The **Go scheduler** is responsible for:
  - Mapping goroutines onto OS threads.
  - Deciding when each goroutine runs and for how long.
  - Efficiently handling thousands of goroutines across a few OS threads.

-----------------------------------------------------------
3. Goroutines vs. Threads
-----------------------------------------------------------
| Feature                 | Goroutine (Go)                    | Thread (OS Level)                 |
|-------------------------|-----------------------------------|-----------------------------------|
| **Definition**          | Lightweight managed by Go runtime | Heavyweight managed by OS kernel  |
| **Memory Usage**        | ~2 KB per goroutine (very small)  | ~1–2 MB per thread                |
| **Management**          | Managed by Go runtime             | Managed by OS kernel              |
| **Scheduling**          | Handled by Go Scheduler           | Handled by OS scheduler           |
| **Creation Time**       | Very fast                         | Relatively slow                   |
| **Usage**               | Concurrency                       | Concurrency and Parallelism       |

👉 **Concurrency** means dealing with multiple tasks at once (not necessarily simultaneously).
👉 **Parallelism** means executing multiple tasks simultaneously (requires multiple CPU cores).

Goroutines are designed primarily for **concurrent** execution, 
but when combined with multiple OS threads and CPU cores, 
they can also achieve parallelism.

-----------------------------------------------------------
4. How to Create a Goroutine
-----------------------------------------------------------
You can launch a goroutine simply by prefixing a function call with the `go` keyword:

    go myFunction()

This tells the Go runtime to execute `myFunction()` in a separate goroutine, 
while the main program continues its execution without waiting.

Example:

    go fmt.Println("This runs concurrently!")

-----------------------------------------------------------
5. Communication Between Goroutines
-----------------------------------------------------------
Goroutines can share information and synchronize using **channels**.
Channels act as *pipes* that allow goroutines to send and receive data safely.

Example:

    ch := make(chan string)
    go func() {
        ch <- "Hello from goroutine!"
    }()
    msg := <-ch
    fmt.Println(msg)

-----------------------------------------------------------
6. Advantages of Goroutines
-----------------------------------------------------------
✅ Extremely lightweight — thousands of goroutines can run simultaneously.  
✅ Easy to use — no need for explicit thread management.  
✅ Safe communication via channels (no shared memory race conditions).  
✅ Scalable concurrency model — great for I/O-bound and network applications.

-----------------------------------------------------------
7. Summary
-----------------------------------------------------------
- Goroutines are lightweight, concurrent units of execution managed by the Go runtime.  
- They differ from OS threads in being smaller, faster, and more efficient.  
- The Go scheduler maps thousands of goroutines onto a small number of threads.  
- Communication between goroutines is done safely through **channels**.  
- Goroutines form the foundation of Go’s concurrency and parallelism capabilities.

In short:
> "Threads are managed by the operating system, but Goroutines are managed by Go itself."

*/

package main

import (
	"fmt"
	"time"
)

func sayHello(name string) {
	fmt.Println("Hello", name)
}

func main() {
	// Example 1: Basic goroutine
	go fmt.Println("Hi there from goroutine!")
	fmt.Println("Main function is running...")
	time.Sleep(500 * time.Millisecond)

	// Example 2: Multiple goroutines
	people := []string{"Rose", "Erich", "Amelia"}
	for _, person := range people {
		go sayHello(person)
	}
	time.Sleep(1 * time.Second)

	// Example 3: Anonymous function as goroutine
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Println("Anonymous Goroutine:", i)
			time.Sleep(300 * time.Millisecond)
		}
	}()

	for i := 0; i < 3; i++ {
		fmt.Println("Main:", i)
		time.Sleep(300 * time.Millisecond)
	}

	time.Sleep(1 * time.Second)
}