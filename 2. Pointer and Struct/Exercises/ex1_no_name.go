// Package main demonstrates basic slice operations in Go using pointers.
// The program includes several functions that manipulate a slice of integers:
// 
// 1. AddElement: Takes a pointer to a slice and an integer, and appends
//    the integer to the end of the slice. The order of elements must remain unchanged.
//
// 2. FindMin: Takes a pointer to a slice and returns the smallest value
//    in the slice. If the slice is empty, it returns 0.
//
// 3. ReverseSlice: Takes a pointer to a slice and reverses the order
//    of its elements in place. The function does not return anything
//    because the changes are made directly to the referenced slice.
//
// 4. SwapElements: Takes a pointer to a slice and two indices (i and j).
//    It swaps the elements at these indices if both indices are valid.
//    If any index is invalid, the slice remains unchanged.
//
// The main function demonstrates how each of these functions works
// by performing various operations on a sample slice.

package main

import (
	"fmt"
)

func main() {
	numbers := []int{1, 2, 3, 4, 5}

	fmt.Println("Original slice:", numbers)

	AddElement(&numbers, 6)
	fmt.Println("After AddElement:", numbers)

	fmt.Println("Min value:", FindMin(&numbers))

	ReverseSlice(&numbers)
	fmt.Println("After ReverseSlice:", numbers)

	SwapElements(&numbers, 1, 4)
	fmt.Println("After SwapElements (swap index 1 and 4):", numbers)
}

func AddElement(numbers *[]int, element int) {
	*numbers = append(*numbers, element)
}

func FindMin(numbers *[]int) int {
	if len(*numbers) == 0 {
		return 0
	}
	min := (*numbers)[0]
	for _, value := range *numbers {
		if value < min {
			min = value
		}
	}
	return min
}

func ReverseSlice(numbers *[]int) {
	slice := *numbers
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
	*numbers = slice
}

func SwapElements(numbers *[]int, i, j int) {
	slice := *numbers
	if i < 0 || j < 0 || i >= len(slice) || j >= len(slice) {
		return
	}
	slice[i], slice[j] = slice[j], slice[i]
	*numbers = slice
}