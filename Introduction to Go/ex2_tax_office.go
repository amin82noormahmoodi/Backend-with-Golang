// This program calculates the annual tax a person must pay based on their income (in coins).
// The tax is calculated in a progressive (tiered) manner as follows:
// - The first 100 coins are taxed at 5%
// - The next 400 coins are taxed at 10%
// - The next 500 coins are taxed at 15%
// - Any remaining income above 1000 coins is taxed at 20%
// The program reads the annual income, computes the total tax according to these brackets,
// rounds the result down to the nearest integer, and prints it as an integer value.

package main

import (
	"fmt"
	"math"
)

func main() {
	var income float64
	fmt.Print("Enter income (coins): ")
	fmt.Scan(&income)

	tax := calculateTax(income)
	fmt.Println(int(math.Floor(tax)))
}

// calculateTax computes tax progressively based on income thresholds.
func calculateTax(income float64) float64 {
	var tax float64

	switch {
	case income <= 100:
		tax = 0.05 * income

	case income <= 500:
		tax = (0.05 * 100) + (0.10 * (income - 100))

	case income <= 1000:
		tax = (0.05 * 100) + (0.10 * 400) + (0.15 * (income - 500))

	default:
		tax = (0.05 * 100) + (0.10 * 400) + (0.15 * 500) + (0.20 * (income - 1000))
	}

	return tax
}