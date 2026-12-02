# Worker Pool

## Goal

Process many jobs with a fixed number of workers and shut down cleanly.

## Checklist

- [ ] Job and result types
- [ ] Jobs channel and results channel
- [ ] Fixed worker count
- [ ] `sync.WaitGroup` and channel close
- [ ] Preserve or sort results by job ID
- [ ] Context cancellation
- [ ] Graceful shutdown without losing buffered results

## Practice

1. Build a pool with three workers and ten jobs.
2. Return one result per job.
3. Add a failing job and make sure the error reaches the caller.
4. Verify with an atomic counter that no more than three jobs run at once.
5. Cancel halfway and confirm the producer and workers stop.

## Notes

<!-- Where can this deadlock if result collection is slow? -->

_Not started yet._