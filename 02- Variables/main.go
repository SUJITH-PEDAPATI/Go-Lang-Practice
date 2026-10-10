package main

import "fmt"

const LoginToken string = "ghibrish" //Public Variable

func main() {
	var username string = "Sujith"
	fmt.Println(username)
	fmt.Printf("variables is of Type: %T \n", username)

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("variables is of Type: %T \n", isLoggedIn)

	var smallVal uint8 = 123
	fmt.Println(smallVal)
	fmt.Printf("variables is of Type: %T \n", smallVal)

	var smallFloat float32 = 255.346578674523
	fmt.Println(smallFloat)
	fmt.Printf("variables is of Type: %T \n", smallFloat)

	//default values and Aliases
	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("Variable is of Type: %T \n", anotherVariable)

	// Implicit type
	var website = "LearnCodeDot.in"
	fmt.Println(website)
	fmt.Printf("Variable is of Type: %T \n", website)

	// no Var Style
	numberOfUser := 3000000 //Delcared only inside the method, not used gloablly
	fmt.Println(numberOfUser)

	fmt.Println(LoginToken)
	fmt.Printf("Variable is of Type: %T \n", LoginToken)
}
