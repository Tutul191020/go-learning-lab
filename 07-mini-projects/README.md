# 07 · Mini Projects

This is where separate topics become one runnable application. Each project gets
its own subfolder, a README, and tests.

## Project ideas

Pick one at a time. Do not start the next until the current one runs end to end.

1. **Task CLI** — add, list, complete, and delete tasks stored in JSON.
2. **URL shortener** — HTTP API, base62 codes, redirects, click counts.
3. **Bookmarks API** — CRUD API backed by PostgreSQL.
4. **Log analyzer** — read a log file, aggregate levels, emit JSON.
5. **URL checker** — concurrent HTTP checks with a worker pool and timeouts.
6. **File organizer** — move files into folders by extension, with a dry run.
7. **Rate limiter** — token bucket middleware with tests.

## Rules

- Each project gets `README.md`, code, and tests.
- Include run instructions and example commands.
- Keep configuration in flags or environment variables, not hardcoded.
- Handle shutdown and errors like a real service.
- Write down what was hard before moving on.

## Done when

- Someone else can clone the repo and run it from the README
- The happy path and at least one failure path are tested
- `go vet ./...` and `go test -race ./...` pass

## Notes

<!-- What did I build, what broke, what would I change next? -->

_Not started yet._