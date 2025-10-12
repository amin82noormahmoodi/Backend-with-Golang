// 🧠 Educational Example: Structs in Go
// This example demonstrates defining, initializing, accessing, comparing,
// and using slices of structs in Go.

package main

import "fmt"

// Define a struct type to represent a student
type Student struct {
	FirstName string
	LastName  string
	Age       int
	Major     string
}

func main() {
	// 1️⃣ Default (zero-value) initialization
	var s1 Student
	fmt.Printf("Default struct: %+v\n\n", s1)

	// 2️⃣ Full initialization with field names
	s2 := Student{
		FirstName: "Olivia",
		LastName:  "Martin",
		Age:       18,
		Major:     "Electrical Engineering",
	}
	fmt.Printf("Full initialization: %+v\n\n", s2)

	// 3️⃣ Partial initialization (remaining fields = zero values)
	s3 := Student{FirstName: "Jack", Age: 24}
	fmt.Printf("Partial initialization: %+v\n\n", s3)

	// 4️⃣ Initialization using positional values (order-sensitive)
	s4 := Student{"Sophia", "Smith", 19, "Computer Engineering"}
	fmt.Printf("Positional initialization: %+v\n\n", s4)

	// 5️⃣ Anonymous struct example
	tmp := struct {
		ProductName string
		Price       int
	}{
		ProductName: "Chips",
		Price:       40000,
	}
	fmt.Printf("Anonymous struct: %+v\n\n", tmp)

	// 6️⃣ Accessing and updating struct fields
	s5 := Student{
		FirstName: "Ella",
		Major:     "Mechanical Engineering",
		Age:       20,
	}
	fmt.Printf("Before update: %s\n", s5.FirstName)
	s5.FirstName = "Anna"
	fmt.Printf("After update: %s\n\n", s5.FirstName)

	// 7️⃣ Comparing structs
	s6 := Student{FirstName: "Oliver", Major: "Robotics", Age: 28}
	s7 := Student{FirstName: "Oliver", Major: "Robotics", Age: 28}
	s8 := Student{FirstName: "John", Major: "Robotics", Age: 28}
	fmt.Println("Compare s6 and s7:", s6 == s7) // true
	fmt.Println("Compare s6 and s8:", s6 == s8) // false
	fmt.Println()

	// 8️⃣ Slice of structs
	type Person struct {
		Name      string
		Age       int
		Favorites []string
	}

	people := []Person{
		{Name: "Emily", Age: 20, Favorites: []string{"running", "watch TV"}},
		{Name: "Joe", Age: 30, Favorites: []string{"chess"}},
	}

	fmt.Println("List of people:")
	for i, v := range people {
		fmt.Printf("%d. Name: %s | Age: %d | Favorites: ", i+1, v.Name, v.Age)
		for j, f := range v.Favorites {
			fmt.Printf("%d. %s ", j+1, f)
		}
		fmt.Println()
	}
}