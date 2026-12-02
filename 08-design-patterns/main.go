package main

import "fmt"

func main() {
	fmt.Println("08 · Design Patterns")
	fmt.Println()
	fmt.Println("Planned patterns:")
	for _, pattern := range []string{
		"functional options",
		"strategy",
		"decorator",
		"factory",
		"singleton",
		"repository",
		"middleware",
		"circuit breaker",
	} {
		fmt.Println("  -", pattern)
	}

	fmt.Println()
	fmt.Println("Create one subfolder per pattern, with a README and a test.")
	fmt.Println("A pattern is done only when you can explain the problem it removes.")

	// TODO:
	// 1. Pick one pattern.
	// 2. Write the simplest code that shows the problem.
	// 3. Apply the pattern.
	// 4. Add a test that proves the benefit.
	// 5. Note when not to use it.
}
