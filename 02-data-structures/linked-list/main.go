package main

import "fmt"

// Node is a starting point for the linked list.
type Node struct {
	Value int
	Next  *Node
}

func main() {
	head := &Node{Value: 1, Next: &Node{Value: 2, Next: &Node{Value: 3}}}
	for node := head; node != nil; node = node.Next {
		fmt.Print(node.Value, " ")
	}
	fmt.Println()

	// TODO:
	// 1. Add PushFront and PushBack.
	// 2. Implement InsertAt, RemoveAt, and Reverse.
	// 3. Track the length.
	// 4. Make it generic with List[T].
}
