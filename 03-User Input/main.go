package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "Welcome to user input"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the Rating for our Pizza?")

	// Comma OK || err OK
	input, _ := reader.ReadString('\n')
	fmt.Println("Thanks for Rating! ", input)
	fmt.Printf("Type of this input is %T", input)
}
