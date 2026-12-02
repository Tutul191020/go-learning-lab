# Goroutines

## Goal

Run work concurrently and wait for it safely.

## Checklist

- [ ] Start a goroutine with `go`
- [ ] Wait with `sync.WaitGroup`
- [ ] Observe a data race with `-race`
- [ ] Fix the race with a mutex or atomic
- [ ] Bound concurrency with a semaphore
- [ ] Propagate the first error and cancel remaining work

## Practice

1. Run three functions concurrently and wait for all of them.
2. Intentionally introduce a race on a counter, then fix it.
3. Compute squares in parallel while preserving input order.
4. Add a worker limit and verify the peak concurrency.
5. Cancel all workers when one job fails.

## Notes

<!-- What did the race detector report? How did I fix it? -->

_Not started yet._