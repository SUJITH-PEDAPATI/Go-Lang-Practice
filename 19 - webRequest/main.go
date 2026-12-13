package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://flipkart.com"

func main() {
	fmt.Println("LCO Web Request!")
	response, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	fmt.Printf("response is of %t\n", response)
	defer response.Body.Close() /// Caller's Reponsibility

	dataBytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}
	content := string(dataBytes)
	fmt.Println("Content of the page is ", content)
}
