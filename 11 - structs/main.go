package main

import "fmt"

func main() {
	fmt.Println("Structs in golang.")
	/// No inheritance in golang; no super or parent
	hitesh := User{"Hitesh", "hitesh@go.dev", true, 32}
	fmt.Println(hitesh)
	fmt.Printf("HItesh detailes are: %+v\n", hitesh)
	fmt.Printf("Name is %v, and email is %v.", hitesh.Name, hitesh.Email)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
