/*
Topic: Type Assertion and Type Switch in Go

In Go, interfaces allow us to store values of any type that implements specific methods. 
However, sometimes we need to retrieve the **underlying concrete value** stored inside an interface variable.
To achieve this, Go provides two main mechanisms: **Type Assertion** and **Type Switch**.

------------------------------------------------------------
1. Type Assertion
------------------------------------------------------------
A type assertion is a way to extract the concrete value from an interface variable.
The syntax is:

    value := x.(T)

Here:
- `x` is an interface variable.
- `T` is the type we want to assert.
- If `x` actually holds a value of type `T`, the assertion succeeds and returns that value.
- Otherwise, the program will **panic**.

To avoid panic, we use the “comma ok” idiom:

    value, ok := x.(T)

If the assertion succeeds → `ok` is true and `value` is the extracted value.  
If it fails → `ok` is false and `value` is the zero value of type `T`.  
This approach makes type assertion **safe** and prevents runtime errors.

Type assertions are especially useful when dealing with:
- Values stored as `interface{}` (the empty interface)
- JSON decoding results
- Reflection or dynamic data handling

------------------------------------------------------------
2. Type Switch
------------------------------------------------------------
A type switch is a special form of the `switch` statement that operates on types instead of values.
It allows you to perform **different actions depending on the concrete type** held by an interface.

Syntax:

    switch v := x.(type) {
    case int:
        fmt.Println("Integer:", v)
    case string:
        fmt.Println("String:", v)
    default:
        fmt.Println("Unknown type")
    }

In this form:
- `x` is an interface variable.
- `v` is assigned the concrete value if the case matches.
- The `type` keyword (not a specific type) is used after the dot.
- Each case specifies a type, not a value.

Type switches are useful for writing flexible code that can handle various data types dynamically, 
without needing manual assertions for each possible type.

------------------------------------------------------------
3. The Empty Interface (interface{})
------------------------------------------------------------
An empty interface is defined as:

    var anyValue interface{}

It can hold a value of **any type** because every type in Go implements zero or more methods,
and the empty interface requires none.  
Therefore, it’s the most general type in Go.

Examples of where the empty interface is used:
- The `fmt.Println()` function, which accepts arguments of any type.
- Generic data structures like maps or slices that store mixed types.
- APIs and frameworks that handle arbitrary data formats.

------------------------------------------------------------
Summary:
------------------------------------------------------------
- `interface{}` allows you to hold values of any type.
- Type assertion lets you extract the underlying value of a specific type.
- Type switch allows you to perform type-specific operations dynamically.

Together, these mechanisms make Go’s type system both **strongly typed** and **flexible**, 
providing the power to write dynamic, polymorphic, and type-safe programs.
*/

package main

import (
	"fmt"
	"reflect"
)

//
// Comprehensive examples for:
// - empty interface (interface{})
// - type assertion (a.(T))
// - comma-ok idiom (value, ok := a.(T))
// - type switch (switch v := a.(type) { ... })
// - common pitfalls: panic on bad assertion, typed-nil interfaces, pointer vs value assertions
//

// Person is used in several examples below.
type Person struct {
	Name string
	Age  int
}

func main() {
	fmt.Println("=== 1) empty interface basics ===")
	emptyInterfaceExamples()

	fmt.Println("\n=== 2) direct type assertion (unsafe -> panic) ===")
	unsafeAssertionExample()

	fmt.Println("\n=== 3) safe assertion with comma-ok idiom ===")
	safeAssertionExamples()

	fmt.Println("\n=== 4) type switch usage and patterns ===")
	typeSwitchExamples()

	fmt.Println("\n=== 5) pointer vs value assertions ===")
	pointerVsValueExamples()

	fmt.Println("\n=== 6) interface nil vs typed-nil (important pitfall) ===")
	typedNilExample()

	fmt.Println("\n=== 7) working with collections of interface{} ===")
	collectionsExample()
}

//////////////////////////
// 1) empty interface basics
//////////////////////////

func emptyInterfaceExamples() {
	// empty interface can hold any value
	var a interface{}
	fmt.Printf("initial a: %#v (type=%T)\n", a, a) // nil

	// store different types
	a = "hello"
	fmt.Printf("now a: %#v (type=%T)\n", a, a)

	a = 42
	fmt.Printf("now a: %#v (type=%T)\n", a, a)

	a = Person{Name: "Alice", Age: 30}
	fmt.Printf("now a: %#v (type=%T)\n", a, a)

	// common uses:
	//  - fmt.Println accepts interface{}
	//  - JSON decoding into interface{}
	//  - generic containers before generics arrived
}

//////////////////////////
// 2) unsafe assertion -> panic demonstration
//////////////////////////

func unsafeAssertionExample() {
	var x interface{} = "I am a string"

	// this will succeed:
	v := x.(string)
	fmt.Println("asserted string:", v)

	// but the following would panic at runtime if uncommented:
	// y := x.(int)
	// fmt.Println("this never prints because of panic:", y)

	// To demonstrate a panic but not crash the whole program,
	// call a function that recovers from panic:
	funcThatPanicsOnWrongAssertion()
}

func funcThatPanicsOnWrongAssertion() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic caused by bad assertion:", r)
		}
	}()

	var something interface{} = 3.14
	// This will panic because something stores float64, not int
	fmt.Println("About to assert a float64 value to int (will panic)...")
	_ = something.(int) // panic here
	// unreachable
}

//////////////////////////
// 3) safe assertion with comma-ok idiom
//////////////////////////

func safeAssertionExamples() {
	var a interface{} = "Quera"

	// form 1: basic
	if s, ok := a.(string); ok {
		fmt.Println("a is string:", s)
	} else {
		fmt.Println("a is not string")
	}

	// form 2: when you need the asserted value but also want to test
	// try asserting to an unexpected type
	if n, ok := a.(int); ok {
		fmt.Println("a as int:", n)
	} else {
		fmt.Println("a is not int, ok is false; safe no-panic")
	}

	// you can assert to an interface type as well
	var rw interface{} = []byte("bytes")
	// assert to []byte
	if b, ok := rw.([]byte); ok {
		fmt.Printf("rw is []byte, len=%d\n", len(b))
	}
}

//////////////////////////
// 4) type switch usage and patterns
//////////////////////////

func typeSwitchExamples() {
	cases := []interface{}{
		"hello",
		123,
		3.1415,
		true,
		[]int{1, 2, 3},
		map[string]int{"a": 1},
		Person{Name: "Zoe", Age: 25},
		&Person{Name: "Ptr", Age: 99},
	}

	for i, v := range cases {
		fmt.Printf("\ncase #%d: value=%#v\n", i+1, v)
		switch val := v.(type) {
		case string:
			fmt.Println("  type=string, length:", len(val))
		case int:
			fmt.Println("  type=int, doubled:", val*2)
		case float64:
			fmt.Println("  type=float64, approx:", val)
		case bool:
			fmt.Println("  type=bool, truth:", val)
		case []int:
			fmt.Println("  type=[]int, elements:", val)
		case map[string]int:
			fmt.Println("  type=map[string]int, keys count:", len(val))
		case Person:
			fmt.Printf("  type=Person value: %+v\n", val)
		case *Person:
			fmt.Printf("  type=*Person pointer to: %+v\n", val)
		default:
			fmt.Println("  type not handled explicitly:", reflect.TypeOf(v))
		}
	}

	// You can also switch on the concrete type to run different code paths
	// and you can use a type switch to do type-based processing.
}

//////////////////////////
// 5) pointer vs value assertions
//////////////////////////

func pointerVsValueExamples() {
	pv := Person{Name: "Value", Age: 20}
	var i interface{} = pv
	// i holds a Person value (not a pointer)

	// The following:
	if _, ok := i.(Person); ok {
		fmt.Println("i contains Person value (ok)")
	}
	if _, ok := i.(*Person); ok {
		fmt.Println("i contains *Person pointer (this will not print)")
	}

	// Now put a pointer in the interface
	pp := &Person{Name: "Pointer", Age: 50}
	i = pp
	if _, ok := i.(*Person); ok {
		fmt.Println("i contains *Person pointer (ok)")
	}
	if _, ok := i.(Person); ok {
		fmt.Println("i contains Person value (this will not print)")
	}

	// Key takeaway:
	// An interface's dynamic type is the concrete type that was stored.
	// Assertion must match that exact concrete type (including pointer-ness).
}

//////////////////////////
// 6) interface nil vs typed-nil pitfall
//////////////////////////

func typedNilExample() {
	var i interface{} // i == nil
	fmt.Println("i is nil:", i == nil)

	// create a typed-nil: an interface that holds a typed nil pointer
	var p *Person = nil
	var j interface{} = p
	fmt.Println("j (typed-nil) is nil?:", j == nil)
	// j != nil because its dynamic type is *Person, even though the value is nil.
	// This is a common source of bugs when returning interface{} that may carry a nil pointer.

	// Detecting typed-nil:
	if j == nil {
		fmt.Println("j is nil (not the case)")
	} else {
		fmt.Println("j is not nil: dynamic type:", reflect.TypeOf(j))
	}
}

//////////////////////////
// 7) working with collections of interface{}
//////////////////////////

func collectionsExample() {
	items := []interface{}{
		"string",
		7,
		&Person{Name: "Anna", Age: 27},
		[]byte("raw"),
	}

	for idx, it := range items {
		fmt.Printf("\nitems[%d] type=%T value=%#v\n", idx, it, it)

		// common pattern: switch on type and then process
		switch v := it.(type) {
		case string:
			fmt.Println("  it's a string:", v)
		case int:
			fmt.Println("  it's an int:", v)
		case *Person:
			fmt.Println("  it's a *Person with name:", v.Name)
		case []byte:
			fmt.Println("  it's []byte length:", len(v))
		default:
			fmt.Println("  unknown type, using reflect:", reflect.TypeOf(it))
		}
	}
}