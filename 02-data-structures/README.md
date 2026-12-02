# 02 · Data Structures

Implement the core structures from scratch, then compare them with the standard
library. The point is understanding the trade-offs, not memorizing code.

| Topic | I will practice | Target complexity |
| --- | --- | --- |
| [Linked list](linked-list/) | Nodes, traversal, insertion, deletion, reversal | Push front O(1), search O(n) |
| [Stack](stack/) | LIFO, slice backing, empty errors | Push/pop O(1) amortized |
| [Queue](queue/) | FIFO, circular buffer, wrap-around | Enqueue/dequeue O(1) amortized |
| [Hash map](hashmap/) | Hashing, buckets, collisions, resizing | Average O(1), worst O(n) |

## Rules

- Write the structure before looking at the standard library implementation.
- Add tests for empty, single-element, and boundary cases.
- State the time complexity in the README notes.
- Explain when I would use the standard library instead.

## Done when

- The implementation runs and is tested
- I can draw the pointers or buckets on paper
- I can explain the worst-case behavior
- A benchmark or small comparison is added (optional but useful)

## Useful commands

```bash
go test ./02-data-structures/...
go test -race ./02-data-structures/...
```