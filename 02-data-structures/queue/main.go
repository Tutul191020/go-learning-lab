package main

import "fmt"

func main() {
	queue := []string{"first", "second"}
	queue = append(queue, "third")
	fmt.Println("starter queue:", queue)

	// TODO:
	// 1. Wrap this in a Queue type with Enqueue, Dequeue, and Peek.
	// 2. Replace the slice shifting with a circular buffer.
	// 3. Test wrap-around and growth.
}
