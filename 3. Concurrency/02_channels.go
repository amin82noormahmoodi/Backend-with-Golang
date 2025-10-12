package main

import (
	"fmt"
	"time"
)

/*
-------------------------------------------------------------
📘 Buffered Channels in Go

In Go, channels are a way for goroutines to communicate with each other and synchronize execution.
They act like a pipe that allows data to flow from one goroutine to another.

🧩 Definition:
Channels are declared using the `make` function:
    c := make(chan Type)
By default, channels are unbuffered — meaning that sending and receiving operations
are synchronized and block until both sender and receiver are ready.

🧱 Buffered Channels:
A buffered channel can store a limited number of elements before blocking.
You create one by passing a buffer size as the second argument:
    c := make(chan int, 2)
This channel can hold up to 2 integer values before send operations block.

⚠️ Zero Value of Channels:
Uninitialized channels have the zero value `nil`, and using them causes a runtime error (deadlock).

💬 Sending and Receiving:
Use the `<-` operator to send and receive data:
    c <- 10      // send value
    x := <-c     // receive value

Channels follow FIFO (First In, First Out) order.

🧨 Deadlock:
If a goroutine sends to a channel that has no receiver (and buffer is full),
the program will hang and trigger a deadlock.

🔒 Closing a Channel:
The `close()` function signals that no more values will be sent on a channel.
After closing, values can still be received until the buffer is empty.

    close(c)

Reading from a closed channel returns the zero value and `ok == false`.

📦 One-Way Channels:
Functions can declare channels as send-only (`chan<-`) or receive-only (`<-chan`).

🔄 Select Statement:
`select` is like `switch`, but it works with channels.
It allows waiting on multiple channel operations simultaneously.

🔁 Range Over Channels:
A closed channel can be iterated using `for range` to read all remaining values.

-------------------------------------------------------------
*/

func main() {

	// Example 1: Buffered Channel
	c := make(chan int, 2)
	c <- 10
	c <- 20
	fmt.Println(<-c)
	fmt.Println(<-c)

	// Example 2: Deadlock Demonstration (commented to avoid runtime error)
	// c <- 30 // would cause deadlock if buffer is full and no receiver

	// Example 3: Closing Channel and Reading Remaining Data
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)

	for {
		val, ok := <-ch
		if !ok {
			fmt.Println("Channel closed")
			break
		}
		fmt.Println("Received:", val)
	}

	// Example 4: One-way Channels
	sendData := func(ch chan<- string, msg string) {
		ch <- msg
	}
	receiveData := func(ch <-chan string) {
		fmt.Println("Received message:", <-ch)
	}
	messageCh := make(chan string, 1)
	go sendData(messageCh, "Hello from one-way channel!")
	go receiveData(messageCh)
	time.Sleep(500 * time.Millisecond)

	// Example 5: Using select with multiple channels
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "Message from channel 1"
	}()
	go func() {
		time.Sleep(500 * time.Millisecond)
		ch2 <- "Message from channel 2"
	}()
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}

	// Example 6: Range over channel
	rangeCh := make(chan int, 2)
	rangeCh <- 100
	rangeCh <- 200
	close(rangeCh)
	for val := range rangeCh {
		fmt.Println("Range received:", val)
	}
}