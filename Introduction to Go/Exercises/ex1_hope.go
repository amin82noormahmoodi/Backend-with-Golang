// This program simulates a modified version of the traditional "Hope" game.
// In this game, two integers p and q are given.
// Players count from 1 up to q, one number at a time.
// When the current number i is a multiple of p, instead of saying the number,
// the player says the word "Hope" repeated (i / p) times.
// The program prints all the correct words and numbers that should be said during the game.



package main

import "fmt"
import "strings"

var p int
var q int

func main() {
	var p int
	var q int

	fmt.Print("Enter p :")
	fmt.Scan(&p)
	fmt.Print("Enter q :")
	fmt.Scan(&q)

	for i:=1; i<=q; i++ {
		r := i%p
		o := i/p
		if r==0 {
			result := strings.Repeat("Hope ", o)
			fmt.Println(result)
		} else {
			fmt.Println(i)
		}
	}
}