// 🧠 Educational Example: Deep Dive into Structs in Go
// This example demonstrates Composition, Struct Embedding, and Pointers to Structs.

package main

import "fmt"

//
// =======================================================
// 1️⃣ COMPOSITION — ساخت یک struct از structهای ساده‌تر
// =======================================================
//
// 💡 Composition means "has-a" relationship between structs.
// For example: Computer has a CPU, has a Memory, and has a Storage.
//

// Define basic components
type CPU struct {
	Brand string
	Core  int
	Speed float32 // in GHz
}

type Memory struct {
	Capacity       int // in GB
	FrequencyInMHz int
}

type Storage struct {
	Capacity int    // in GB
	Type     string // e.g., SSD or HDD
}

// Define a composed struct that contains other structs
type Computer struct {
	cpu     CPU
	memory  Memory
	storage Storage
}

//
// =======================================================
// 2️⃣ STRUCT EMBEDDING — نوع خاصی از Composition (is-a رابطه)
// =======================================================
//
// 💡 Struct embedding is used when one struct "is-a" type of another.
// Example: Electrical is a Product, Clothing is a Product.
//

type Product struct {
	Name  string
	Price int
}

type Electrical struct {
	Product        // Embedded struct
	WarrantyMonths int
}

type Clothing struct {
	Product        // Embedded struct
	Size     string
	Material string
}

//
// =======================================================
// 3️⃣ POINTER TO STRUCT — اشاره‌گر به استراکت
// =======================================================
//
// 💡 When passing a struct to a function, Go copies it by value.
// To modify the original struct inside a function, we must use a pointer.
//

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

// Function that modifies struct through a pointer
func incrementAge(p *Person) {
	p.Age++
}

func main() {

	// ------------------------------
	// 🧩 Part 1: Composition Example
	// ------------------------------
	c := CPU{Brand: "Intel", Core: 8, Speed: 4.5}
	m := Memory{Capacity: 16, FrequencyInMHz: 3200}
	s := Storage{Capacity: 512, Type: "SSD"}

	comp := Computer{cpu: c, memory: m, storage: s}
	fmt.Printf("Computer Info: %+v\n", comp)
	fmt.Println("CPU Cores:", comp.cpu.Core)
	fmt.Println("Memory Capacity:", comp.memory.Capacity)
	fmt.Println()

	// ------------------------------
	// 🧩 Part 2: Struct Embedding Example
	// ------------------------------
	cl := Clothing{}
	cl.Name = "Shirt"
	cl.Price = 300
	cl.Size = "S"
	cl.Material = "Cotton"

	el := Electrical{
		Product:        Product{Name: "Lamp", Price: 40},
		WarrantyMonths: 12,
	}

	fmt.Printf("Clothing Struct: %+v\n", cl)
	fmt.Printf("Electrical Struct: %+v\n", el)
	fmt.Println()

	// Accessing embedded fields directly (no dot chain needed)
	fmt.Println("Electrical Name (embedded field):", el.Name)
	fmt.Println("Clothing Price (embedded field):", cl.Price)
	fmt.Println()

	// ------------------------------
	// 🧩 Part 3: Pointer to Struct Example
	// ------------------------------
	p := Person{FirstName: "John", LastName: "Doe", Age: 40}

	// Create a pointer to the struct
	ptr := &p
	fmt.Println("Pointer Access:", ptr.FirstName) // Access via pointer
	ptr.FirstName = "Bob"                         // Modify via pointer
	fmt.Println("Modified Name:", p.FirstName)
	fmt.Println()

	// Pass struct pointer to function
	fmt.Println("Age before increment:", p.Age)
	incrementAge(&p)
	fmt.Println("Age after increment:", p.Age)
}