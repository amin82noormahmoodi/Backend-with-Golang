/*
Airline Agency

An airline agency wants to identify which countries the phone calls received last month came from.
Write a program that reads the phone numbers and determines which countries they belong to.

Input:
- The first line contains an integer n (1 ≤ n ≤ 100), the number of countries.
- The next n lines each contain a country name and its phone code separated by a space (e.g., "Iran +98").
- The next line contains an integer q (1 ≤ q ≤ 100), the number of phone calls.
- The following q lines each contain one phone number.

Output:
The output should contain q lines, where the i-th line corresponds to the i-th phone number.
If the number starts with a known country code, print the country name.
Otherwise, print "Invalid Number".

Guarantees:
- All country codes are three digits long.
- All phone numbers contain only digits 0–9.
- All country codes and phone numbers start with a '+' sign.

Example:
Input:
3
Iran +98
Belgium +32
Denmark +45
5
+989121111111
+3345678908765
+4591702938
+32475884063
+4593832038

Output:
Iran
Invalid Number
Denmark
Belgium
Denmark
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	// fmt.Print("Enter n : ")
	scanner.Scan()
	text := scanner.Text()
	n, _ := strconv.Atoi(text)

	codes_countries := make(map[string]string)
	codes := make([]string, n)
	numbers := []string{}
	final_countries := []string{}

	for i := 0; i < n; i++ {
		// fmt.Print("Enter info (Country - Code): ")
		scanner.Scan()
		infoLine := strings.TrimSpace(scanner.Text())
		parts := strings.Fields(infoLine)
		codes_countries[parts[1]] = parts[0]
		codes[i] = parts[1]
	}

	// fmt.Print("Enter q : ")
	scanner.Scan()
	text = scanner.Text()
	q, _ := strconv.Atoi(text)

	for i := 0; i < q; i++ {
		// fmt.Print("Enter number: ")
		scanner.Scan()
		number := strings.TrimSpace(scanner.Text())
		numbers = append(numbers, number)
	}

	for _, number := range numbers {
		found := false
		for _, code := range codes {
			if strings.Contains(number, code) {
				final_countries = append(final_countries, codes_countries[code])
				found = true
				break
			}
		}
		if !found {
			final_countries = append(final_countries, "Invalid Number")
		}
	}

	for _, country := range final_countries {
		fmt.Println(country)
	}
}
