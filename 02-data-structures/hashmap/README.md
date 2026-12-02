# Hash Map

## Goal

Understand what a map does internally by building a small one.

## Checklist

- [ ] Hash function
- [ ] Buckets
- [ ] Collision handling (separate chaining)
- [ ] `Put`, `Get`, `Delete`
- [ ] Length tracking
- [ ] Load factor and resizing
- [ ] Iterating keys
- [ ] Comparison with Go's built-in `map`

## Practice

1. Implement a `map[string]int` replacement with separate chaining.
2. Test overwriting an existing key.
3. Test many keys to force a resize.
4. Delete keys and verify the length.
5. Explain why Go's map does not guarantee iteration order.

## Complexity notes

_Average O(1), worst O(n) when every key collides. Write down why._

## Notes

<!-- What happens to existing entries when the bucket count doubles? -->

_Not started yet._