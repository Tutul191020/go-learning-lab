# Queue

## Goal

Implement FIFO behavior without the O(n) shifting that a naive slice queue
causes.

## Checklist

- [ ] `Enqueue`, `Dequeue`, `Peek`
- [ ] `Len` and `IsEmpty`
- [ ] Empty-queue sentinel error
- [ ] Circular buffer with head, tail, and size
- [ ] Growth when the buffer is full
- [ ] Wrap-around behavior tested

## Practice

1. Implement a ring-buffer queue.
2. Test what happens after filling the buffer, dequeuing, and enqueuing again.
3. Use the queue to simulate a print queue or task queue.
4. Compare the ring buffer with `queue = queue[1:]`.
5. Add a test that verifies FIFO order across a resize.

## Complexity notes

_Enqueue and dequeue should be O(1) amortized. Explain the resize cost._

## Notes

<!-- Which index update caused the first bug? -->

_Not started yet._