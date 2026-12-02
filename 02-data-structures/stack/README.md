# Stack

## Goal

Implement LIFO behavior and learn where a stack shows up in real programs.

## Checklist

- [ ] `Push`, `Pop`, `Peek`
- [ ] `Len` and `IsEmpty`
- [ ] Empty-stack sentinel error
- [ ] Zero value is usable
- [ ] Clear popped references to avoid retaining memory

## Practice

1. Implement a generic `Stack[T]` backed by a slice.
2. Return an error instead of panicking when popping an empty stack.
3. Use the stack to check balanced parentheses.
4. Use the stack to evaluate a small postfix expression.
5. Add tests for `()[]{}`, `([)]`, and an empty string.

## Complexity notes

_Push and pop should be O(1) amortized. Explain why._

## Notes

<!-- What did I learn about slice capacity and retained references? -->

_Not started yet._