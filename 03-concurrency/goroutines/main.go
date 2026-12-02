package main

import (
	"fmt"
	"sync"
)

func main() {
	var waitGroup sync.WaitGroup
	for i := 1; i <= 3; i++ {
		waitGroup.Add(1)
		go func(worker int) {
			defer waitGroup.Done()
			fmt.Println("worker", worker)
		}(i)
	}
	waitGroup.Wait()

	// TODO:
	// 1. Add a shared counter and run with `go run -race .`.
	// 2. Fix the race with a mutex or atomic.
	// 3. Bound concurrency with a semaphore.
	// 4. Cancel all workers when one job fails.
}
