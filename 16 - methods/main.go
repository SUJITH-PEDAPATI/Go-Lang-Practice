package main

import "fmt"

func main() {
	fmt.Println("Structs in golang.")
	/// No inheritance in golang; no super or parent
	hitesh := User{"Hitesh", "hitesh@go.dev", true, 32, 16}
	fmt.Println(hitesh)
	fmt.Printf("HItesh detailes are: %+v\n", hitesh)
	fmt.Printf("Name is %v, and email is %v.", hitesh.Name, hitesh.Email)
	hitesh.GetStatus()
	hitesh.NewEmail()
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
	oneAge int
}

func (u User) GetStatus() {
	fmt.Println("Is User active ?", u.Status)
}

func (u User) NewEmail() {
	u.Email = "test@go.dev"
	fmt.Println("Email of the User is: ", u.Email)
}
