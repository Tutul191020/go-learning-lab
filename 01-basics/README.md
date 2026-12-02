# 01 · Basics

The foundation: how Go declares data, organizes behavior, and composes types.
Everything here is a small standalone program.

| Topic | I will practice |
| --- | --- |
| [Variables](variables/) | `var`, `:=`, constants, `iota`, zero values, conversions |
| [Functions](functions/) | Multiple returns, variadics, closures, `defer`, generics |
| [Structs](structs/) | Constructors, methods, embedding, JSON tags, receivers |
| [Interfaces](interfaces/) | Implicit implementation, type switches, `Stringer`, `error` |

## Done when

- The program runs with `go run .`
- I can explain the difference between a value and a pointer receiver
- At least one test covers validation or an edge case
- Notes are filled in and the topic is ticked in the root README

## Useful commands

```bash
cd 01-basics/variables
go run .
go test ./01-basics/...
```