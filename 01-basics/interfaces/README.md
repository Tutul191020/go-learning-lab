# Interfaces

## Goal

Write code that depends on behavior instead of concrete types.

## Checklist

- [ ] Implicit interface satisfaction
- [ ] Small interfaces defined near the consumer
- [ ] Interface values and the nil-interface trap
- [ ] Type assertions
- [ ] Type switches
- [ ] `fmt.Stringer`
- [ ] Custom errors and `errors.As`
- [ ] `sort.Interface`

## Practice

1. Define a `Shape` interface with `Area`, `Perimeter`, and `Name`.
2. Implement rectangle, circle, and triangle.
3. Sort a slice of shapes by area.
4. Add a validation error type and inspect it with `errors.As`.
5. Explain why a nil pointer stored in an interface is not `nil`.

## Notes

<!-- What surprised me? What bug did I hit? What rule should I remember? -->

_Not started yet._