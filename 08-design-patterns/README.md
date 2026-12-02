# 08 · Design Patterns

Patterns are tools for specific pressures, not a checklist. Each one here should
be followed by a one-line explanation of the problem it solved.

## Planned patterns

- [ ] Functional options — configurable constructors without breaking callers
- [ ] Strategy — interchangeable pricing, validation, or compression algorithms
- [ ] Decorator — logging, retries, and metrics around an existing interface
- [ ] Factory — choose an implementation from configuration
- [ ] Singleton — one process-wide resource with `sync.Once`
- [ ] Repository — isolate persistence from business logic
- [ ] Middleware — compose HTTP behavior with `http.Handler`
- [ ] Circuit breaker — fail fast when a dependency is unhealthy

## Rules

- Start with the simplest code that works.
- Add a pattern only when a second use case or a real constraint appears.
- Prefer composition over inheritance; Go has no classes.
- Keep interfaces small and define them where they are used.
- Write a test that proves the pattern's benefit, not just its shape.

## Layout

Create one subfolder per pattern when I start it:

```text
08-design-patterns/
├── functional-options/
├── strategy/
└── ...
```

Each subfolder gets a README explaining:

1. The problem
2. The pattern
3. A small example
4. When **not** to use it

## Notes

<!-- Which pattern did I overuse? Which one made the code simpler? -->

_Not started yet._