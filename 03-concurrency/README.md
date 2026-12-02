# 03 · Concurrency

Go makes starting a goroutine easy. The real skill is knowing when it stops and
who owns the shared state.

| Topic | I will practice |
| --- | --- |
| [Goroutines](goroutines/) | `go`, `sync.WaitGroup`, bounding work, race detector |
| [Channels](channels/) | Buffered/unbuffered, `select`, closing, pipelines, cancellation |
| [Worker pool](worker-pool/) | Jobs, results, fixed workers, graceful shutdown |
| [Mutex](mutex/) | `sync.Mutex`, `sync.RWMutex`, `atomic`, deadlocks |

## Rules for every exercise

- Every goroutine has a clear exit path.
- The sender closes the channel.
- `context.Context` is the first parameter when cancellation matters.
- Bound concurrency; never start one goroutine per item by default.
- Run `go test -race ./...` and fix every report.

## Done when

- The program exits without leaked goroutines
- Cancellation is tested, not just described
- The race detector is clean
- I can explain the ownership of every shared variable

## Useful commands

```bash
go test -race ./03-concurrency/...
go run ./03-concurrency/goroutines
go run -race ./03-concurrency/channels
```