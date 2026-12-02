# 05 · HTTP

Build a small JSON API with the standard library, then test it without opening a
browser.

## Checklist

- [ ] `http.HandleFunc` and `http.ServeMux`
- [ ] Method and path patterns (`GET /users/{id}`)
- [ ] Reading and validating JSON request bodies
- [ ] Status codes and consistent error responses
- [ ] Middleware: logging, request ID, recovery
- [ ] `context` from `r.Context()`
- [ ] `httptest` for handler tests
- [ ] Server timeouts
- [ ] Graceful shutdown on SIGINT/SIGTERM

## Practice

1. Build `/healthz`.
2. Add CRUD for an in-memory user resource.
3. Return `404`, `409`, and `422` in the right situations.
4. Add request logging and a panic-recovery middleware.
5. Test every route with `httptest`.
6. Start the server and exercise it with `curl`.

## Project idea

A bookmarks API with create, list, get, update, and delete endpoints. Persist
data in memory first; move it to a database in section 06.

## Notes

<!-- Which middleware runs first? Why does that order matter? -->

_Not started yet._