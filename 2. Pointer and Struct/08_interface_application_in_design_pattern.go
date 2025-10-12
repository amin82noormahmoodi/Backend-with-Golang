/*
Topic: Using Interfaces in the Decorator Design Pattern (Go)

------------------------------------------------------------
1. Introduction to the Decorator Pattern
------------------------------------------------------------
The **Decorator Pattern** is a *structural design pattern* that allows you to dynamically 
add new behaviors or responsibilities to an object **without modifying its original structure**.

It follows the principle of **Composition over Inheritance**, meaning that instead of 
subclassing existing types, we "wrap" them with new types that add functionality.

In Go, we use **interfaces**, **structs**, and **composition** to implement decorators elegantly.

------------------------------------------------------------
2. Why Use Interfaces in the Decorator Pattern?
------------------------------------------------------------
In Go, interfaces define **a set of behaviors**. 
When we design a decorator, the decorator struct must implement the same interface 
as the original object so that both can be used interchangeably.

This allows multiple decorators to be **chained** together, dynamically extending 
the object's behavior without rewriting existing code.

------------------------------------------------------------
3. Real-World Example: Pizza Customization System
------------------------------------------------------------
Imagine a pizza shop where you have different base pizzas, and customers can 
add extra cheese, tomato, or other toppings. 

Each topping adds extra cost to the pizza, but we don’t want to change 
the original pizza’s code every time we introduce a new topping.

With the **Decorator Pattern**, we can wrap one pizza object inside another 
and incrementally add behavior (e.g., cost).

------------------------------------------------------------
4. Implementation Steps
------------------------------------------------------------
Step 1: Define an interface representing a pizza.
Step 2: Create a concrete type (like VeggiePizza) implementing that interface.
Step 3: Create decorator structs (like CheeseTopping, TomatoTopping) that also 
        implement the same interface but contain a reference to another pizza.
Step 4: Wrap pizzas inside decorators to add functionality dynamically.

------------------------------------------------------------
5. Advantages of Using Decorator Pattern in Go
------------------------------------------------------------
✅ Promotes open/closed principle — classes are open for extension, closed for modification.  
✅ Avoids complex inheritance hierarchies.  
✅ Allows flexible and dynamic composition of behaviors.  
✅ Clean and modular code design using interfaces.  

------------------------------------------------------------
6. Example: Implementing the Pizza Decorator System
------------------------------------------------------------
*/

package main

import "fmt"

// Step 1: Define a Pizza interface
type Pizza interface {
	getPrice() int
	getDescription() string
}

// Step 2: Define a base pizza type
type VeggiePizza struct{}

func (p *VeggiePizza) getPrice() int {
	return 15
}

func (p *VeggiePizza) getDescription() string {
	return "Veggie Pizza"
}

// Step 3: Define the first decorator — Cheese Topping
type CheeseTopping struct {
	pizza Pizza
}

func (c *CheeseTopping) getPrice() int {
	return c.pizza.getPrice() + 10
}

func (c *CheeseTopping) getDescription() string {
	return c.pizza.getDescription() + " + Extra Cheese"
}

// Step 4: Define the second decorator — Tomato Topping
type TomatoTopping struct {
	pizza Pizza
}

func (t *TomatoTopping) getPrice() int {
	return t.pizza.getPrice() + 5
}

func (t *TomatoTopping) getDescription() string {
	return t.pizza.getDescription() + " + Tomato Topping"
}

// Step 5: Define another decorator — Olive Topping (optional for demonstration)
type OliveTopping struct {
	pizza Pizza
}

func (o *OliveTopping) getPrice() int {
	return o.pizza.getPrice() + 7
}

func (o *OliveTopping) getDescription() string {
	return o.pizza.getDescription() + " + Olive Topping"
}

// Step 6: Demonstration
func main() {
	// Base pizza
	var pizza Pizza = &VeggiePizza{}
	fmt.Printf("%s costs %d$\n", pizza.getDescription(), pizza.getPrice())

	// Add cheese topping
	pizzaWithCheese := &CheeseTopping{pizza: pizza}
	fmt.Printf("%s costs %d$\n", pizzaWithCheese.getDescription(), pizzaWithCheese.getPrice())

	// Add tomato on top of cheese
	pizzaWithCheeseAndTomato := &TomatoTopping{pizza: pizzaWithCheese}
	fmt.Printf("%s costs %d$\n", pizzaWithCheeseAndTomato.getDescription(), pizzaWithCheeseAndTomato.getPrice())

	// Add olive topping on top of tomato and cheese
	fullLoadedPizza := &OliveTopping{pizza: pizzaWithCheeseAndTomato}
	fmt.Printf("%s costs %d$\n", fullLoadedPizza.getDescription(), fullLoadedPizza.getPrice())
}

/*
------------------------------------------------------------
7. Output:
------------------------------------------------------------
Veggie Pizza costs 15$
Veggie Pizza + Extra Cheese costs 25$
Veggie Pizza + Extra Cheese + Tomato Topping costs 30$
Veggie Pizza + Extra Cheese + Tomato Topping + Olive Topping costs 37$

------------------------------------------------------------
8. Summary:
------------------------------------------------------------
- Each topping acts as a wrapper around another pizza.
- All pizzas (base or decorated) implement the same interface.
- You can chain decorators indefinitely.
- The pattern is powerful for dynamically composing behavior at runtime.

This is how **interfaces** in Go enable clean and extensible design 
using the **Decorator Pattern**.
*/