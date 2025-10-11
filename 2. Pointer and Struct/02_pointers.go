package main

import "fmt"

/*
Pointer Tutorial in Go

Pointers are variables that store memory addresses of other variables.
They are useful when you want:
- To modify a variable in multiple places (call by reference)
- To avoid copying large amounts of data

Key concepts:
1. Defining a pointer:
   var p *int  // p is a pointer to an int

2. Nil pointer:
   - When a pointer is declared but not assigned, its value is nil (no address)

3. Referencing:
   - Get the memory address of a variable using & operator
   - Example: p = &a

4. Dereferencing:
   - Access or modify the value stored at the address a pointer points to using * operator
   - Example: *p = 20

5. Using pointers in functions:
   - Call by value: passing a variable copies the value
   - Call by reference: passing a pointer allows modifying the original variable

6. Using new():
   - Creates a new variable of a given type and returns a pointer to it
*/

func main() {
    fmt.Println("=== Basic Pointer Example ===")
    
    // Define an integer variable
    var a int = 24
    fmt.Println("Value of a:", a)
    
    // Define a pointer to int
    var p *int
    fmt.Println("Initial pointer p:", p) // nil because not assigned yet
    
    // Referencing: get the address of a
    p = &a
    fmt.Println("Pointer p after referencing a:", p)
    
    // Dereferencing: access value at address
    fmt.Println("Value at pointer p (*p):", *p)
    
    // Modify value using dereferencing
    *p = 20
    fmt.Println("Value of a after modifying via pointer:", a)

    fmt.Println("\n=== Pointer in Function Example ===")
    
    // Call by value
    a = 25
    ChangeVariable(a)
    fmt.Println("After ChangeVariable (call by value):", a) // unchanged

    // Call by reference
    ChangeVariableByAddress(&a)
    fmt.Println("After ChangeVariableByAddress (call by reference):", a) // changed

    fmt.Println("\n=== Using new() ===")
    
    // Create a pointer using new
    strPointer := new(string)
    *strPointer = "example"
    fmt.Println("Value at strPointer:", *strPointer)
    fmt.Println("Address stored in strPointer:", strPointer)
}

// Function using call by value
func ChangeVariable(myVariable int) {
    myVariable += 1
}

// Function using call by reference (pointer)
func ChangeVariableByAddress(address *int) {
    *address += 1
}