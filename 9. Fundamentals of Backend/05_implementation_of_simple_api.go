/*
Simple API Implementation in Go

This lesson demonstrates how to create a very simple API for a store using Go.

Theory:

1. HTTP Server:
   To create an API, the first step is to start an HTTP server.
   The server listens on a specific port and handles incoming HTTP requests.

2. Handler Functions:
   Handlers are functions that respond to requests to a specific endpoint (URL path).
   - http.ResponseWriter: used to write the response back to the client.
     - Write([]byte): write data in the response body.
     - Header(): access and modify HTTP headers.
     - WriteHeader(statusCode int): set the HTTP status code.
   - *http.Request: represents the incoming HTTP request.
     - Method: the HTTP method used (GET, POST, etc.).
     - URL: the requested URL.
     - Header: HTTP request headers.

3. JSON Response:
   APIs often return data in JSON format.
   - Use structs to define the data model.
   - Use encoding/json package to marshal Go structs into JSON.
   - Set proper "Content-Type" headers to "application/json".

4. Testing the API:
   You can use tools like curl to test endpoints:
     curl http://localhost:8000/welcome
     curl http://localhost:8000/products

Endpoints in this example:
- /welcome : returns a welcome message.
- /products : returns a list of products in JSON format.
*/

package main

import (
    "encoding/json"
    "fmt"
    "net/http"
)

// Product struct defines the product data model
type Product struct {
    ID    int     `json:"ID"`
    Name  string  `json:"Name"`
    Price float64 `json:"Price"`
    Count int     `json:"Count"`
}

// Handler for the welcome page
func welcomePage(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome to Store!"))
}

// Handler for listing all products in JSON
func allProducts(w http.ResponseWriter, r *http.Request) {
    sampleProducts := []Product{
        {ID: 1, Name: "Paper", Price: 1000, Count: 300},
        {ID: 2, Name: "Pencil", Price: 5000, Count: 1000},
        {ID: 3, Name: "Marker", Price: 20000, Count: 5},
    }

    // Print request details to console for learning purposes
    fmt.Println("Request Headers:")
    for key, values := range r.Header {
        fmt.Printf("%s: %v\n", key, values)
    }
    fmt.Printf("HTTP Method: %s\n", r.Method)
    fmt.Printf("Path: %s\n", r.URL.Path)

    // Set response headers and status code
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    // Encode and write JSON response
    json.NewEncoder(w).Encode(sampleProducts)
}

func main() {
    // Register endpoints and handlers
    http.HandleFunc("/welcome", welcomePage)
    http.HandleFunc("/products", allProducts)

    // Start the HTTP server on port 8000
    fmt.Println("Server is running at http://localhost:8000")
    err := http.ListenAndServe(":8000", nil)
    if err != nil {
        fmt.Println("Error:", err)
    }
}