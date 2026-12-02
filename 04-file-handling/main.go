package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	path := filepath.Join(os.TempDir(), "go-learning-lab.txt")
	if err := os.WriteFile(path, []byte("hello from file handling\n"), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read:", err)
		os.Exit(1)
	}
	fmt.Printf("read from %s:\n%s", path, data)

	if err := os.Remove(path); err != nil {
		fmt.Fprintln(os.Stderr, "cleanup:", err)
	}

	// TODO:
	// 1. Read a file line by line with bufio.Scanner.
	// 2. Convert CSV to JSONL.
	// 3. Copy a file with a buffered loop.
	// 4. Replace a file atomically with temp file + rename.
}
