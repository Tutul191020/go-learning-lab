package main

import "fmt"

func main() {
	values := make(chan int, 3)
	for i := 1; i <= 3; i++ {
		values <- i * i
	}
	close(values)

	for value := range values {
		fmt.Println("received", value)
	}

	// TODO:
	// 1. Build generation -> square -> collection stages.
	// 2. Merge two channels into one.
	// 3. Add context cancellation and verify the pipeline stops.
	// 4. Close each channel from its sender.
}
