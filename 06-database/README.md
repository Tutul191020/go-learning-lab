# 06 · Database

Connect Go to PostgreSQL with `database/sql` and keep SQL out of the HTTP
handlers.

## Checklist

- [ ] Install and import a driver (`pgx` stdlib adapter)
- [ ] `sql.Open`, `PingContext`, connection pool settings
- [ ] CRUD with `ExecContext`, `QueryContext`, `QueryRowContext`
- [ ] `context.Context` on every query
- [ ] `sql.ErrNoRows` handling
- [ ] `rows.Close()` and `rows.Err()`
- [ ] Transactions with `BeginTx`
- [ ] Parameterized queries (no string concatenation)
- [ ] Migrations and schema changes
- [ ] Repository interface with an in-memory implementation for tests

## Practice

1. Create a `users` table with a unique email.
2. Implement `Create`, `GetByID`, `List`, `Update`, and `Delete`.
3. Map missing rows to a domain `ErrNotFound`.
4. Add a transaction that transfers a value between two rows.
5. Run the same tests against an in-memory repository and Postgres.
6. Explain why tests should not require a live database by default.

## Notes

<!-- What does rows.Err() catch? Why is defer db.Close() not enough? -->

_Not started yet._