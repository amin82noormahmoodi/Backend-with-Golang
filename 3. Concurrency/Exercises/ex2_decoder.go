/*
In this exercise, you are required to design a system that receives encrypted information,
decodes it, and then returns the decoded information.

What you need to do:
You need to implement a function named `StartDecipher` with the following signature:

func StartDecipher(senderChan chan string, decipherer func(encrypted string) string) chan string

Inputs:
1. senderChan: A channel of type string without a buffer that will be used to send encrypted information.
2. decipherer: A function that takes the encrypted string as input and returns the decoded string.

Output:
This function should return a channel of type string with a buffer of size 5, where the decoded strings will be sent sequentially.

Details:
1. The output channel should be buffered with a capacity of 5.
2. The `StartDecipher` function should return the output channel immediately.
3. The function should work correctly as long as the output channel buffer is not full.
4. The function should process the decoded information concurrently.

*/

package main

func StartDecipher(senderChan chan string, decipherer func(encrypted string) string) chan string {
	out := make(chan string, 5)

	go func() {
		for s := range senderChan {
			out <- decipherer(s)
		}
	}()

	return out
}
