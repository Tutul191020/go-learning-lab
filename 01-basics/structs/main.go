package main

import "fmt"

// Person is a starting point. Add fields, a constructor, and methods.
type Person struct {
	Name string
	Age  int
}

func main() {
	person := Person{Name: "Your name", Age: 0}
	fmt.Printf("starter struct: %+v\n", person)

	// TODO:
	// 1. Add a NewPerson constructor with validation.
	// 2. Add a pointer method that changes a field.
	// 3. Marshal the struct to JSON and hide one field with a tag.
}
