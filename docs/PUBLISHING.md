# Publishing cpool

Use this checklist before publishing the repository publicly. It is written for
the current package shape without requiring implementation changes.

## Current Package Shape

- Module path: `github.com/cxons/cpool`
- Public import path: `github.com/cxons/cpool/pool`
- Main constructor: `pool.NewPool(pool.Config{...})`
- Main operations: `QueryRow`, `Query`, `Exec`, `Ping`, `Begin`, and `Close`
- Transaction completion methods: `Commit` and `RollBack`

Implementation details such as the real pgx wrapper, spy connection, waiter,
connection type, and callback-based connection helper are now hidden behind
unexported names. That keeps the user-facing API much smaller. `CPool` is still
visible in `go doc`, but it has an unexported method, so code outside this
package cannot implement it. Decide whether `CPool` should remain public before
tagging a release.

## API Contract To Publish

Document these behaviors clearly:

- Users must configure a positive `MaxConn`.
- Users should configure a positive `MaxLifetime` if they expect released
  connections to be reused.
- `Query` holds a connection until the returned rows are closed or exhausted.
- Users should always call `rows.Close()`, usually with `defer`.
- `Begin` holds a connection until `Commit` or `RollBack`.
- Users should always call either `Commit` or `RollBack` for every transaction.
- `Close` closes idle connections and wakes waiters, but in-use connections are
  only closed when returned to the pool.
- Scanning follows pgx behavior, including nullable column handling.
- Context cancellation is passed into acquire and pgx operations.
- If the pool cannot acquire or create a connection, operations return an error
  such as `ErrMaxConn`, `ErrPoolClosed`, or the context error.

## Verification Commands

Run these before creating a release tag:

```sh
go test ./...
go test ./... -race
go test -run '^$' -bench=. -benchmem ./...
```

If a test can block while waiting for pool capacity, run it with an outer
timeout while debugging:

```sh
timeout 30s go test ./...
timeout 30s go test ./... -race
```

## Recommended Tests Before v0.1.0

The current tests cover important acquire, release, close, and destroy paths,
mostly through spy connections. Before public release, add or run checks for:

- Real `NewPool` connection creation against Postgres.
- `QueryRow`, `Query`, `Exec`, `Ping`, and `Begin` with a real database.
- Rows release on full iteration, early close, scan error, and query error.
- Transaction release after commit, rollback, operation error, and repeated
  completion calls.
- Context timeout while waiting for an exhausted pool.
- Context timeout during slow queries such as `select pg_sleep(...)`.
- Pool close while goroutines are waiting.
- Pool close while connections are in use.
- Race detector coverage for concurrent acquire, release, query, and close.

## Failure Modes To Simulate

Production-like failure tests are especially useful for a pool:

- Restart Postgres while queries are running.
- Kill a backend with `pg_terminate_backend`.
- Mix many short statements with slow `pg_sleep` calls.
- Exhaust the pool with more goroutines than `MaxConn`.
- Cancel contexts while goroutines are waiting for a connection.
- Cancel contexts while queries or transactions are in progress.

## Benchmarks To Add

Good first benchmarks:

- `BenchmarkQuerySimple`
- `BenchmarkExecConcurrent`
- `BenchmarkPoolContention_100Goroutines`
- `BenchmarkTxLifecycle`

Run them with:

```sh
go test -run '^$' -bench=. -benchmem ./...
```

## GitHub Release Steps

This workspace is not currently a Git repository. A normal first publish flow
would be:

```sh
git init
git add .
git commit -m "Initial cpool release"
git branch -M main
git remote add origin git@github.com:cxons/cpool.git
git push -u origin main
```

Then create a pre-v1 tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

Before tagging, choose and add a license. If you want other people to use the
library, an explicit license matters.

## Release Notes Template

```text
cpool v0.1.0

Initial pre-release of cpool, a small pgx-backed connection pool for Go.

Includes:
- Pool creation with max connection, max idle, and max lifetime settings.
- QueryRow, Query, Exec, Ping, and transaction helpers.
- Context-aware acquire behavior.
- Acquire, release, close, and destroy tests, including race-detector coverage.

Notes:
- This is a v0 release. API and behavior may change.
- Prefer pgxpool for mature production pooling requirements.
```
