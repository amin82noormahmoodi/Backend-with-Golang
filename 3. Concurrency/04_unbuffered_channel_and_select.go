// unbuffered_channel_and_select_demo.go
// --------------------------------------------------------------
// 📘 THEORY: Unbuffered Channels, Blocking Operations, and Select in Go
//
// 1. **Unbuffered Channel**:
// In Go, an unbuffered channel is created using the `make(chan Type, 0)` syntax.
// An unbuffered channel doesn't have a buffer, meaning the sender will block until the receiver is ready.
// This causes blocking operations where the program execution waits for data to be passed through the channel.
//
// 2. **Blocking Operations**:
// When a goroutine sends data to an unbuffered channel or waits to receive data from it, the goroutine blocks until
// the other side (sender/receiver) is ready. This is called a **Blocking Operation**. For example:
//    - The sender goroutine waits until the receiver reads the data.
//    - The receiver goroutine waits until the sender writes data.
//
// 3. **Select Statement**:
// Go provides a `select` statement to handle multiple channel operations.
// The `select` works like a `switch` but for channels and can handle cases where operations on multiple channels
// might block. The `select` allows for non-blocking operations using the `default` case.
// If no channel operation is ready, the `default` case will be executed instead of blocking.
//
// 4. **Use of Default**:
// The `default` case in `select` is used to prevent blocking if no channels are ready for communication.
// It provides an alternate execution path to avoid waiting for a channel operation to complete.
// Without `default`, if no case is ready, the program will block and wait for one of the channels to be ready.
//
// --------------------------------------------------------------

package main

import (
	"fmt"
	"time"
)

func main() {
	// Create an unbuffered channel
	unbufferedChannel := make(chan string, 0)

	// Simulate a goroutine sending data after 5 seconds
	go func() {
		time.Sleep(5 * time.Second)
		unbufferedChannel <- "hello"
	}()

	// Example 1: Blocking operation without select
	// The main goroutine will block here until a message is received on the unbuffered channel.
	fmt.Println("Started")
	fmt.Println(<-unbufferedChannel) // This will block until the message is sent
	fmt.Println("Finished")

	// Example 2: Non-blocking operation using select
	// The main goroutine will not block here, even if the message is not ready.
	select {
	case msg := <-unbufferedChannel:
		// Will print after 5 seconds, once the message is received
		fmt.Println("Received:", msg)
	default:
		// If the message is not ready yet, this will be printed instead
		fmt.Println("Channel was too slow")
	}

	// Example 3: Blocking operation with select
	// This will block and wait for the message to be received before proceeding.
	select {
	case msg := <-unbufferedChannel:
		// This will print after 5 seconds
		fmt.Println("After 5 seconds")
		fmt.Println(msg)
	}
}