/*
JSON in Go - Theory and Usage

1. Raw String Literal
In Go, strings can be represented in two ways: double-quoted strings and raw string literals.
- Double-quoted strings: "Hello"
  Escapes like \n and \t are processed.
- Raw string literals: `Hello`
  Escapes are not processed, and line breaks/spaces are preserved.
Raw strings are particularly useful for working with JSON or file paths.

Example:
    str := `Hello
    How    are you?`
    fmt.Println(str)
Output:
Hello
How    are you?

2. JSON Overview
JSON (JavaScript Object Notation) is a lightweight format for data exchange.
In Go, we use the "encoding/json" package to handle JSON serialization and deserialization.

- Marshaling: Convert Go objects to JSON.
- Unmarshaling: Convert JSON to Go objects.

3. Marshaling
- json.Marshal(v interface{}) ([]byte, error)
  Converts a Go object to a JSON byte slice.
- json.MarshalIndent(v interface{}, prefix string, indent string) ([]byte, error)
  Like Marshal but with formatted indentation for readability.

Only exported fields (starting with uppercase) are included in JSON output.
You can use struct tags to change JSON key names:
Example:
    type Person struct {
        Name  string `json:"FirstName"`
        Age   int    `json:"Age"`
        Email string `json:"ElectronicMail"`
    }

4. Unmarshaling
- json.Unmarshal(data []byte, v interface{}) error
  Converts JSON byte slice into a Go object (struct, map, etc.)
  The second argument must be a pointer.
  Only exported fields are considered during unmarshaling.

5. Notes
- Marshal and Unmarshal handle maps, structs, slices, arrays, and basic types.
- MarshalIndent helps to print JSON in a readable format.
- Raw string literals make it easier to represent multi-line JSON strings in code.
*/

package main

import (
	"encoding/json"
	"fmt"
)

type Address struct {
	City    string `json:"City"`
	Street  string `json:"Street"`
	ZipCode string `json:"ZipCode"`
}

type Person struct {
	Name    string  `json:"FirstName"`
	Age     int     `json:"Age"`
	Email   string  `json:"ElectronicMail"`
	Address Address `json:"Address"`
}

func main() {
	// Marshaling a map
	m := map[string]int{
		"gold":   1,
		"silver": 2,
		"bronze": 3,
	}
	bytes, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	fmt.Println("JSON from map:", string(bytes))

	// Marshaling a struct with indentation
	person := Person{
		Name:  "John",
		Age:   30,
		Email: "john@example.com",
		Address: Address{
			City:    "New York",
			Street:  "5th Avenue",
			ZipCode: "10001",
		},
	}
	jsonIndented, err := json.MarshalIndent(person, "", "    ")
	if err != nil {
		panic(err)
	}
	fmt.Println("Indented JSON from struct:\n", string(jsonIndented))

	// Unmarshaling JSON into a struct
	rawJSON := []byte(`{
		"FirstName": "Alice",
		"Age": 25,
		"ElectronicMail": "alice@example.com",
		"Address": {
			"City": "London",
			"Street": "Baker Street",
			"ZipCode": "NW1"
		}
	}`)
	var p Person
	err = json.Unmarshal(rawJSON, &p)
	if err != nil {
		panic(err)
	}
	fmt.Println("Unmarshaled struct:", p)
}