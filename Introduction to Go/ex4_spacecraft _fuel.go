/*
Spaceship Fuel Consumption
A space agency has a project for you! The agency wants you to design a program that will analyze the fuel consumption data of various spaceships and report how many times an arithmetic sequence appears in their fuel usage.

Arithmetic Sequence
An arithmetic sequence is a sequence of numbers where the difference between consecutive terms is constant, such as d. For example, the sequence 3, 5, 7, 9, 11, 13 is an arithmetic sequence with a common difference of 2. It is important to note that since an arithmetic sequence requires at least two consecutive terms, the minimum length of an arithmetic sequence is 3. For example: 3, 5, 7.

Input
The first line contains a positive integer n, representing the number of spaceships, and it is guaranteed to be no greater than 100.
1 ≤ n ≤ 100

In the next n lines, the name of the spaceship and the total fuel consumption over the trip (per hour intervals) are given. For example:

3
Nebula 1000 2000 3000 4000 5000
Stellar 1500 2500 3500 4500 5500
Galactic 1200 2200 3200 5200 6200 7200

In the example above, the spaceship "Nebula" traveled for five hours, and the fuel consumption is provided for five intervals (1-hour intervals). The fuel consumption values are: 1000, 2000, 3000, 4000, and 5000.

The main challenge is to analyze this consumption data and find how many times an arithmetic sequence (with a common difference) appears.

Note: An arithmetic sequence refers to a **contiguous subarray** of numbers, not any subarray.

Example:
Nebula = 6:
1000 2000 3000 4000 5000
1000 2000 3000 4000
1000 2000 3000
2000 3000 4000 5000
2000 3000 4000
3000 4000 5000

Galactic = 2:
1200 2200 3200 (1000 difference and 3 entries)
5200 6200 7200 (1000 difference and 3 entries)

Output
The output should contain n lines, each with the name of the spaceship and the count of how many times an arithmetic sequence appears in its fuel usage data. The results should be sorted first by the count of arithmetic sequences in descending order, and if two spaceships have the same count, they should be sorted alphabetically by name. For example:

Nebula 6
Stellar 6
Galactic 2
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

func isArithmeticSequence(arr []int) bool {
	if len(arr) < 3 {
		return false
	}
	diff := arr[1] - arr[0]
	for i := 2; i < len(arr); i++ {
		if arr[i]-arr[i-1] != diff {
			return false
		}
	}
	return true
}

func countArithmeticSequences(fuelUsage []int) int {
	count := 0
	for start := 0; start < len(fuelUsage)-2; start++ {
		for end := start + 2; end < len(fuelUsage); end++ {
			if isArithmeticSequence(fuelUsage[start:end+1]) {
				count++
			}
		}
	}
	return count
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	nLine := scanner.Text()
	n, _ := strconv.Atoi(strings.TrimSpace(nLine))

	var results []struct {
		name  string
		count int
	}

	for i := 0; i < n; i++ {
		scanner.Scan()
		line := scanner.Text()
		parts := strings.Fields(line)

		name := parts[0]
		var fuelUsage []int
		for _, val := range parts[1:] {
			num, _ := strconv.Atoi(val)
			fuelUsage = append(fuelUsage, num)
		}

		arithmeticCount := countArithmeticSequences(fuelUsage)
		results = append(results, struct {
			name  string
			count int
		}{name, arithmeticCount})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].count == results[j].count {
			return results[i].name < results[j].name
		}
		return results[i].count > results[j].count
	})

	for _, result := range results {
		fmt.Printf("%s %d\n", result.name, result.count)
	}
}