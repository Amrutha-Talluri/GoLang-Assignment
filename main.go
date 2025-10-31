package main

import "fmt"

func defercondition() {
	fmt.Println("Start of the function")

	defer fmt.Println("This is deferred") // will run at the end of main()

	fmt.Println("End of the function")
}

func forloop() {

	for i := 1; i <= 10; i++ {
		fmt.Println("Number:", i)
	}
}

func ifloop() {
	number := 7

	if number%2 == 0 {
		fmt.Println(number, "is even")
	} else {
		fmt.Println(number, "is odd")
	}
}

func whileloop() {
	i := 1

	// while i <= 5
	for i <= 5 {
		fmt.Println("Number:", i)
		i++
	}
}
func abc() {
	num := -5

	switch {
	case num > 0:
		fmt.Println("Positive number")
	case num < 0:
		fmt.Println("Negative number")
	default:
		fmt.Println("Zero")
	}
}

type Person struct {
	Name string
	Age  int
	City string
}

func xyz() {
	p1 := Person{Name: "Amrutha", Age: 25, City: "Hyderabad"}

	fmt.Println("Name:", p1.Name)
	fmt.Println("Age:", p1.Age)
	fmt.Println("City:", p1.City)

	p1.City = "Bangalore"
	fmt.Println("Updated City:", p1.City)
}
func p() {
	x := 5
	p := &x // p is a pointer to x

	fmt.Println("x =", x)   // prints value of x
	fmt.Println("p =", p)   // prints address of x
	fmt.Println("*p =", *p) // prints value stored at address p (same as x)

	// change value using the pointer
	*p = 10
	fmt.Println("x after change =", x)
}
func A() {
	// Declare an array of 5 integers
	var numbers [5]int

	// Assign values
	numbers[0] = 10
	numbers[1] = 20
	numbers[2] = 30
	numbers[3] = 40
	numbers[4] = 50

	// Print all elements
	fmt.Println("Array elements:", numbers)

	// Access specific element
	fmt.Println("First element:", numbers[0])
	fmt.Println("Last element:", numbers[4])

	// Using a loop to print all elements
	fmt.Println("Using for loop:")
	for i := 0; i < len(numbers); i++ {
		fmt.Println("Index", i, "=", numbers[i])
	}
}

func main() {

	fmt.Println("Hello, world")
	forloop()
	whileloop()
	ifloop()
	defercondition()
	abc()
	xyz()
	p()
	A()

}
