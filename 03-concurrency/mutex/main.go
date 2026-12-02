package main

import (
	"fmt"
	"sync"
)

func main() {
	var (
		mu      sync.Mutex
		counter int
	)

	mu.Lock()
	counter++
	mu.Unlock()

	fmt.Println("starter counter:", counter)

	// TODO:
	// 1. Increment the counter from 100 goroutines.
	// 2. Run with `go run -race .` before and after adding the lock.
	// 3. Replace the mutex with atomic.Int64 and compare.
	// 4. Build a concurrency-safe map with sync.RWMutex.
}
