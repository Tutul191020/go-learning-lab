# Mutex

## Goal

Protect shared state correctly and know when atomics are enough.

## Checklist

- [ ] `sync.Mutex` around a critical section
- [ ] `sync.RWMutex` for read-heavy data
- [ ] `atomic.Int64` for a single counter
- [ ] `defer mu.Unlock()`
- [ ] Avoiding lock ordering deadlocks
- [ ] Copying a struct that contains a mutex (don't)

## Practice

1. Run 100 goroutines incrementing a counter with a mutex.
2. Replace the mutex with `atomic.Int64` and compare.
3. Build a concurrency-safe map with `RWMutex`.
4. Implement a bank transfer that is atomic.
5. Explain why a single lock avoids deadlock in the transfer example.

## Notes

<!-- When is a mutex a better choice than an atomic? -->

_Not started yet._