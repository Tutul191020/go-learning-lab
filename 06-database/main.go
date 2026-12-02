package main

import "fmt"

func main() {
	fmt.Println("06 · Database — starter")
	fmt.Println()
	fmt.Println("Suggested path:")
	fmt.Println("  1. Start PostgreSQL with Docker.")
	fmt.Println("  2. Add a driver: go get github.com/jackc/pgx/v5/stdlib")
	fmt.Println("  3. Connect with sql.Open and PingContext.")
	fmt.Println("  4. Implement Create, GetByID, List, Update, and Delete.")
	fmt.Println("  5. Put the SQL behind a UserRepository interface.")
	fmt.Println("  6. Add an in-memory implementation for tests.")

	// TODO:
	// - Create the users table with a unique email.
	// - Map sql.ErrNoRows to a domain ErrNotFound.
	// - Add a transaction and check rows.Err() after iteration.
}
