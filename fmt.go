package main

import "fmt"

func main() {
	firstName := "bread"
	lastName := "butter"

	fmt.Println("hello '", firstName, lastName, "'")

	fmt.Printf("Hello '%s %s'\n", firstName, lastName)
}
