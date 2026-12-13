package main

import "fmt"

func main() {
	defer fmt.Println("World") //Cuts the execution of the function and executes it at the end of the function
	defer fmt.Println("One")
	defer fmt.Println("Two")

	// The deferred functions are executed in LIFO order (Last In First Out)
	fmt.Println("Hello")
	myDefer()
}

func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}
