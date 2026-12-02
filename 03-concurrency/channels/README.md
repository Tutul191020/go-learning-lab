# Channels

## Goal

Use channels for communication and coordination, not just as queues.

## Checklist

- [ ] Unbuffered vs buffered channels
- [ ] Closing a channel and ranging over it
- [ ] Channel direction in function signatures
- [ ] `select` with `ctx.Done()`
- [ ] Pipeline stages
- [ ] Fan-in / merge
- [ ] Timeouts and cancellation

## Practice

1. Build `generate -> square -> collect`.
2. Merge three channels into one.
3. Close the output only after all inputs are drained.
4. Add context cancellation and prove the pipeline stops.
5. Explain why the receiver should not close the channel.

## Notes

<!-- Which select case fired first? What deadlocked? -->

_Not started yet._