package main

import "fmt"

func main() {
	stack := []int{}
	stack = append(stack, 1, 2, 3)
	fmt.Println("starter stack:", stack)

	// TODO:
	// 1. Wrap this in a Stack type with Push, Pop, and Peek.
	// 2. Return an error when popping an empty stack.
	// 3. Use the stack to check balanced brackets.
}
