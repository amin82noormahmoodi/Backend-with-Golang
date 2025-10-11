package main

import "fmt"

func main() {
	// ==============================
	// 1. Array Slicing
	// ==============================
	fmt.Println("1. Array Slicing")

	numbers := [6]int{10, 20, 30, 40, 50, 60}
	fmt.Println("Original array:", numbers)

	slice1 := numbers[1:4] // elements from index 1 to 3
	fmt.Println("slice1 [1:4]:", slice1)
	fmt.Println("Length:", len(slice1), "| Capacity:", cap(slice1))

	slice2 := numbers[:3]  // from start to index 2
	fmt.Println("slice2 [:3]:", slice2)
	fmt.Println("Length:", len(slice2), "| Capacity:", cap(slice2))

	slice3 := numbers[3:]  // from index 3 to end
	fmt.Println("slice3 [3:]:", slice3)
	fmt.Println("Length:", len(slice3), "| Capacity:", cap(slice3))

	slice4 := numbers[:]    // full slice
	fmt.Println("slice4 [:]:", slice4)
	fmt.Println("Length:", len(slice4), "| Capacity:", cap(slice4))

	// Modifying the slice also changes the original array
	slice1[0] = 200
	fmt.Println("After modifying slice1[0]=200")
	fmt.Println("slice1:", slice1)
	fmt.Println("Original array:", numbers)

	// ==============================
	// 2. Creating slices using make
	// ==============================
	fmt.Println("\n2. Creating slices using make")

	// make([]Type, length, capacity)
	sliceMake := make([]int, 3, 5) // length=3, capacity=5
	fmt.Println("sliceMake:", sliceMake)
	fmt.Println("Length:", len(sliceMake), "| Capacity:", cap(sliceMake))

	// Assigning values
	sliceMake[0] = 100
	sliceMake[1] = 200
	sliceMake[2] = 300
	fmt.Println("Updated sliceMake:", sliceMake)
	fmt.Println("Length:", len(sliceMake), "| Capacity:", cap(sliceMake))

	// ==============================
	// 3. Appending elements
	// ==============================
	fmt.Println("\n3. Appending elements")

	// Append adds elements to the slice
	sliceMake = append(sliceMake, 400) // length increases to 4
	sliceMake = append(sliceMake, 500, 600) // adding multiple elements
	fmt.Println("After append:", sliceMake)
	fmt.Println("Length:", len(sliceMake), "| Capacity:", cap(sliceMake))

	// Note: if length exceeds capacity, Go automatically allocates a new underlying array

	// ==============================
	// 4. Summary of len and cap
	// ==============================
	fmt.Println("\n4. len() and cap() functions")

	// len(slice) -> returns the number of elements in the slice
	// cap(slice) -> returns the capacity, i.e., how many elements the slice can hold before needing to allocate a new array

	fmt.Println("sliceMake length:", len(sliceMake)) // current number of elements
	fmt.Println("sliceMake capacity:", cap(sliceMake)) // max elements before reallocation
}