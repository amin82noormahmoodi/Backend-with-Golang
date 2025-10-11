/*
Library

We want to organize the library, and for this task, we need your help.
Each book in the library has a unique ISBN, which is an integer.
In this program, two types of commands can be given, structured as follows:

ADD command:
The format is "ADD ISBN Title", where ISBN is the book's unique identifier
and Title is the book's name.
This command should add the book to the library.
If a book with the same ISBN already exists, its title should be updated
to the new one.

REMOVE command:
The format is "REMOVE ISBN", where ISBN is the identifier of the book.
This command should remove the book with the given ISBN from the library
(if it exists).

Input:
- The first line contains an integer n (1 ≤ n ≤ 100), representing the number of commands.
- The next n lines contain one of the two types of commands described above.

Output:
After processing all commands, print the remaining books in the library.
The books must be sorted alphabetically by their title.
If two books have the same title, sort them by their ISBN in ascending order.
Print the ISBNs, one per line.

Example:
Input:
7
ADD 123 Harry Potter
ADD 12 Zebra
ADD 10 Alice
ADD 21865 Lion
REMOVE 21865
REMOVE 853058038509
ADD 60 Harry Potter

Output:
10
60
123
12
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	n, _ := strconv.Atoi(strings.TrimSpace(scanner.Text()))

	library := make(map[int]string)

	for i := 0; i < n; i++ {
		scanner.Scan()
		line := scanner.Text()
		parts := strings.Fields(line)

		if parts[0] == "ADD" {
			isbn, _ := strconv.Atoi(parts[1])
			title := strings.Join(parts[2:], " ")
			library[isbn] = title
		} else if parts[0] == "REMOVE" {
			isbn, _ := strconv.Atoi(parts[1])
			delete(library, isbn)
		}
	}

	type book struct {
		isbn  int
		title string
	}

	books := []book{}
	for k, v := range library {
		books = append(books, book{k, v})
	}

	sort.Slice(books, func(i, j int) bool {
		if books[i].title == books[j].title {
			return books[i].isbn < books[j].isbn
		}
		return books[i].title < books[j].title
	})

	for _, b := range books {
		fmt.Println(b.isbn)
	}
}