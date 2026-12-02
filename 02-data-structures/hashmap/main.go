package main

import "fmt"

func main() {
	// The built-in map is the baseline. Build your own next.
	counts := map[string]int{"go": 1}
	counts["go"]++
	fmt.Println("starter map:", counts)

	// TODO:
	// 1. Implement a small hash map with buckets and chaining.
	// 2. Add Put, Get, and Delete.
	// 3. Resize when the load factor passes 0.75.
	// 4. Compare the result with the built-in map.
}
