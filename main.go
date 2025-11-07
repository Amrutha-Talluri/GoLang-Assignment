package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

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
func fib() {
	n := 10               // number of terms
	fib := make([]int, n) // create a slice of size n

	// first two terms
	fib[0] = 0
	fib[1] = 1

	// generate the rest
	for i := 2; i < n; i++ {
		fib[i] = fib[i-1] + fib[i-2]
	}

	fmt.Println("Fibonacci sequence:")
	fmt.Println(fib)
}
func max() {
	// Define an array
	numbers := [5]int{10, 25, 5, 30, 15}

	// Assume the first element is the maximum
	max := numbers[0]

	// Loop through the array
	for i := 1; i < len(numbers); i++ {
		if numbers[i] > max {
			max = numbers[i]
		}
	}

	fmt.Println("Array elements:", numbers)
	fmt.Println("Maximum number is:", max)
}

func pal() {
	var word string
	fmt.Print("Enter a word: ")
	fmt.Scanln(&word)

	// Convert to lowercase for case-insensitive comparison
	word = strings.ToLower(word)

	// Check palindrome
	isPalindrome := true
	for i := 0; i < len(word)/2; i++ {
		if word[i] != word[len(word)-1-i] {
			isPalindrome = false
			break
		}
	}

	if isPalindrome {
		fmt.Println(word, "is a palindrome!")
	} else {
		fmt.Println(word, "is not a palindrome.")
	}
}
func sayHello() {
	fmt.Println("Hello from goroutine!")
}

func H() {
	// Start the goroutine
	go sayHello()

	// Print from main function
	fmt.Println("Hello from main!")

	// Wait for goroutine to finish before main exits
	time.Sleep(time.Second)
}
func printNumbers(wg *sync.WaitGroup) {
	defer wg.Done() // signal completion
	for i := 1; i <= 5; i++ {
		fmt.Println("Number:", i)
	}
}

func printLetters(wg *sync.WaitGroup) {
	defer wg.Done() // signal completion
	for ch := 'A'; ch <= 'E'; ch++ {
		fmt.Printf("Letter: %c\n", ch)
	}
}

func group() {
	var wg sync.WaitGroup

	// Add two goroutines to the WaitGroup
	wg.Add(2)

	// Start both goroutines
	go printNumbers(&wg)
	go printLetters(&wg)

	// Wait for both goroutines to finish
	wg.Wait()

	fmt.Println("Both goroutines finished!")
}
func sendNumbers(ch chan int) {
	// Send numbers 1–5 into the channel
	for i := 1; i <= 5; i++ {
		ch <- i
	}

	// Close the channel after sending
	close(ch)
}

func Am() {
	// Create a channel
	ch := make(chan int)

	// Start a goroutine that sends numbers
	go sendNumbers(ch)

	// Receive and print numbers using for-range
	for num := range ch {
		fmt.Println("Received:", num)
	}

	fmt.Println("All numbers received. Channel closed.")
}
func sendMessage(ch chan string) {
	// Sleep for 3 seconds before sending message
	time.Sleep(3 * time.Second)
	ch <- "Hello after 3 seconds!"
}

func Receive() {
	ch := make(chan string)

	// Start a goroutine that sends message after 3 seconds
	go sendMessage(ch)

	select {
	case msg := <-ch:
		fmt.Println("Received:", msg)
	case <-time.After(2 * time.Second):
		fmt.Println("Timeout! The goroutine took too long.")
	}
}
func worker(input <-chan int, output chan<- int) {
	for num := range input {
		output <- num * 2 // multiply by 2 and send to output
	}
	close(output)
}

func G() {
	input := make(chan int)
	output := make(chan int)

	// Start the worker goroutine
	go worker(input, output)

	// Send a number to the worker
	go func() {
		input <- 5
		close(input)
	}()

	// Receive and print the processed result
	for result := range output {
		fmt.Println("Result:", result)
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
	fib()
	max()
	pal()
	H()
	group()
	Am()
	Receive()
	G()

}
