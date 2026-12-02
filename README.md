# Go Learning Lab

A structured, hands-on Go learning journal. I am using this repository to
practice one topic at a time, write down what I learn, and build small projects
that I can actually run.

The folders start with a small runnable starter, not a finished solution. The
real code, notes, and tests appear as I work through each topic — this is a
learning log, not a collection of copied tutorials.

[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![CI](https://github.com/Tutul191020/go-learning-lab/actions/workflows/ci.yml/badge.svg)](https://github.com/Tutul191020/go-learning-lab/actions/workflows/ci.yml)

## Progress

**0 of 17 topics started.** Tick a box when the code runs, the notes are
written, and the commit is pushed.

- [ ] **01 · Basics**
  - [ ] Variables
  - [ ] Functions
  - [ ] Structs
  - [ ] Interfaces
- [ ] **02 · Data Structures**
  - [ ] Linked list
  - [ ] Stack
  - [ ] Queue
  - [ ] Hash map
- [ ] **03 · Concurrency**
  - [ ] Goroutines
  - [ ] Channels
  - [ ] Worker pool
  - [ ] Mutex
- [ ] **04 · File Handling**
- [ ] **05 · HTTP**
- [ ] **06 · Database**
- [ ] **07 · Mini Projects**
- [ ] **08 · Design Patterns**

## How this repository works

For every topic:

1. Open the topic folder and read its `README.md`.
2. Open the starter `main.go` and replace the TODOs with your own code.
3. Run it with `go run .` and write a few tests for the tricky parts.
4. Record what you learned in the **Notes** section of that README.
5. Tick the topic in this checklist and add a row to the learning log.
6. Commit and push.

Every topic already has a runnable starter. Running it proves the setup works
before you write anything:

```bash
go run ./01-basics/variables
go run ./03-concurrency/goroutines
```

**Definition of done:** the code compiles, I can explain it without looking at
the tutorial, at least one test covers the behavior, and the notes contain the
gotchas I hit.

## Structure

```text
go-learning-lab/
├── 01-basics/
│   ├── variables/
│   ├── functions/
│   ├── structs/
│   └── interfaces/
├── 02-data-structures/
│   ├── linked-list/
│   ├── stack/
│   ├── queue/
│   └── hashmap/
├── 03-concurrency/
│   ├── goroutines/
│   ├── channels/
│   ├── worker-pool/
│   └── mutex/
├── 04-file-handling/
├── 05-http/
├── 06-database/
├── 07-mini-projects/
├── 08-design-patterns/
├── .github/workflows/ci.yml
├── go.mod
├── Makefile
└── README.md
```

Each folder has its own README with a goal, checklist, and practice ideas.

## Commands

```bash
go run ./01-basics/variables   # run the code in a topic folder
go test ./...                  # run every test
go test -race ./...            # check for data races
make check                     # format, vet, and test
```

New to the repository? Start with:

```bash
git clone https://github.com/Tutul191020/go-learning-lab.git
cd go-learning-lab
go test ./...
```

## Commit style

I use small, conventional commits so the history shows how the learning
progressed:

```text
feat(basics): practice variables and constants
test(concurrency): add worker pool cancellation cases
docs(http): note middleware ordering
fix(database): handle sql.ErrNoRows in GetByID
```

## Learning log

| Date | Topic | What I built | Commit |
| --- | --- | --- | --- |
| _Add first entry_ | _— _ | _— _ | _— _ |

## Working rules

- **Type it, don't paste it.** If I copy an example, I rewrite it and explain
  every line before committing.
- **Small programs beat giant examples.** Each topic should stay runnable.
- **Errors are part of the exercise.** Return them, wrap them, test them.
- **Concurrency gets `-race`.** No exceptions.
- **Notes are for future me.** Record the bug, the fix, and the rule of thumb.

## Resources

- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)

## Connect

Maintained by [Shariar Islam Tutul](https://github.com/Tutul191020).

If you are reviewing this repository, the commit history and the notes in each
folder are the most honest signal of how I learn.

## License

MIT — see [LICENSE](LICENSE).