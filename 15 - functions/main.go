package main

import "fmt"

func main() {
	fmt.Println("Welcome to lecture on functions")
	greeter()
	greeterTwo()
	result := adder(3, 5)
	fmt.Println("result is: ", result)

	proResult, _ := proAdder(2, 5, 7, 8)
	fmt.Println("pro result is", proResult)
}
func adder(a int, b int) int {
	return a + b
}
func greeterTwo() {
	fmt.Println("Another method")
}
func proAdder(values ...int) (int, string) { // values is a slice
	total := 0
	for _, val := range values {
		total += val
	}
	return total, "Hellow Pro Result"
}
func greeter() {
	fmt.Println("Namaste from golang")
}
