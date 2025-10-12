package main

import "fmt"

///////////////////////////////////////////////////////////
// 📘 Example 1: Methods and Receivers in Go
///////////////////////////////////////////////////////////

/*
In Go, there are no "classes" like in OOP languages (e.g., Java or Python).
However, you can define methods that are *attached to a specific type*.

A method is just a function with a *receiver argument*.
The receiver can be either a value or a pointer to the type.

Syntax:
    func (receiver ReceiverType) MethodName(parameters) returnType { ... }

If the receiver is a value → The method works on a copy of the object.
If the receiver is a pointer → The method can modify the original object.
*/

// Define a simple struct type (acts like a "class" in OOP terms)
type Cat struct {
	Color string
}

// Method with a VALUE receiver
// This method receives a *copy* of the Cat instance.
// Any change made here will not affect the original Cat.
func (c Cat) ChangeColorByValue(color string) {
	c.Color = color
}

// Method with a POINTER receiver
// This method receives the *memory address* of the Cat instance.
// Any modification here directly affects the original object.
func (c *Cat) ChangeColorByReference(color string) {
	c.Color = color
}

///////////////////////////////////////////////////////////
// 📘 Example 2: Interfaces in Go
///////////////////////////////////////////////////////////

/*
An INTERFACE in Go is a type that defines a set of method signatures (behaviors).
Any type that implements *all* those methods automatically "implements" the interface.

There is no "implements" or "extends" keyword in Go.
Go uses *structural typing*: if the structure matches (same methods), it’s compatible.
*/

// Define an interface type with two method signatures
type WashingMachine interface {
	Cleaning()
	Drying()
}

// Define two different struct types that will implement the interface
type Bosch struct{}
type GPlus struct{}

// Bosch implements both methods of WashingMachine
func (machine Bosch) Cleaning() {
	fmt.Println("Bosch Cleaning")
}
func (machine Bosch) Drying() {
	fmt.Println("Bosch Drying")
}

// GPlus also implements both methods of WashingMachine
func (machine GPlus) Cleaning() {
	fmt.Println("GPlus Cleaning")
}
func (machine GPlus) Drying() {
	fmt.Println("GPlus Drying")
}

/*
Notice that both Bosch and GPlus have the same methods (Cleaning and Drying),
so they are considered valid WashingMachine types.
We can use them wherever a WashingMachine is expected.
*/

// This function accepts any type that satisfies the WashingMachine interface.
// This demonstrates *polymorphism* in Go — different types can be used interchangeably.
func CleanAndDry(machine WashingMachine) {
	fmt.Println("Starting cleaning and drying process...")
	machine.Cleaning()
	machine.Drying()
	fmt.Println("Process completed!")
}

///////////////////////////////////////////////////////////
// 📘 Main function to demonstrate both concepts
///////////////////////////////////////////////////////////

func main() {

	// ===== Part 1: Methods with Value vs Pointer Receivers =====
	fmt.Println("=== Method Receiver Demonstration ===")
	persianCat := Cat{Color: "White"}
	fmt.Println("Initial Color:", persianCat.Color)

	// This call uses VALUE receiver (copy of object)
	persianCat.ChangeColorByValue("Black")
	fmt.Println("After ChangeColorByValue:", persianCat.Color) // Still White

	// This call uses POINTER receiver (modifies original)
	persianCat.ChangeColorByReference("Black")
	fmt.Println("After ChangeColorByReference:", persianCat.Color) // Now Black

	fmt.Println("-----------")

	// ===== Part 2: Interfaces and Polymorphism =====
	fmt.Println("=== Interface Demonstration ===")
	b := Bosch{}
	gp := GPlus{}

	// Both Bosch and GPlus implement WashingMachine interface
	CleanAndDry(b)
	CleanAndDry(gp)
}