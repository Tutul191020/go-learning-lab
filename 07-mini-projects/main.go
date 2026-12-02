package main

import "fmt"

func main() {
	fmt.Println("07 · Mini Projects")
	fmt.Println()
	fmt.Println("Pick one and create its own subfolder:")
	for _, idea := range []string{
		"task CLI with JSON persistence",
		"URL shortener with redirects",
		"bookmarks API backed by PostgreSQL",
		"concurrent URL checker",
		"log analyzer that emits JSON",
		"file organizer with a dry-run flag",
	} {
		fmt.Println("  -", idea)
	}

	fmt.Println()
	fmt.Println("Each project needs a README, runnable code, and tests.")

	// TODO:
	// 1. Choose one project.
	// 2. Create a folder with package main.
	// 3. Write the README first: goal, usage, example.
	// 4. Build the smallest working version, then add tests.
}
