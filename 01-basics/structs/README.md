# Structs

## Goal

Model real data with structs and attach behavior with methods.

## Checklist

- [ ] Struct declaration and literals
- [ ] Exported vs unexported fields
- [ ] Constructor functions and validation
- [ ] Value receivers vs pointer receivers
- [ ] Embedding and promoted fields
- [ ] Struct tags and JSON marshaling
- [ ] Methods that mutate state

## Practice

1. Create an `Employee` struct with an embedded `Address`.
2. Validate input in `NewEmployee` and return an error for bad data.
3. Add `ApplyRaise(percent)` with a pointer receiver.
4. Marshal the employee to JSON and hide the salary field with a tag.

## Notes

<!-- What surprised me? What bug did I hit? What rule should I remember? -->

_Not started yet._