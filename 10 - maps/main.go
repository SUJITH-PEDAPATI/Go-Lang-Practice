package main

import "fmt"

func main() {
	fmt.Println("Maps in Go Lang")
	languages := make(map[string]string)
	languages["JS"] = "JavaScript"
	languages["RB"] = "Ruby"
	languages["PY"] = "Python"
	fmt.Println("List of all Languages: ", languages)
	fmt.Println("JS Shorts for: ", languages["JS"])

	delete(languages, "RB") // Remove the keyword "RB" from languages
	fmt.Println("List of all Languages: ", languages)

	//Loop through the mpp;
	for key, value := range languages {
		fmt.Printf(" For Key %v, value is %v\n", key, value)
	}
}
