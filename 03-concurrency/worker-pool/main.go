package main

import "fmt"

// Job is a starting point for the worker pool.
type Job struct {
	ID    int
	Value int
}

func main() {
	jobs := []Job{
		{ID: 1, Value: 2},
		{ID: 2, Value: 3},
	}

	fmt.Println("starter jobs:", jobs)

	// TODO:
	// 1. Create a jobs channel and a results channel.
	// 2. Start a fixed number of workers.
	// 3. Preserve one result per job.
	// 4. Add context cancellation and graceful shutdown.
}
