# cpool

`cpool` is a small PostgreSQL connection pool for Go built on top of
[`pgx/v5`](https://github.com/jackc/pgx). It gives you a compact API for common
database work: `QueryRow`, `Query`, `Exec`, `Ping`, transactions, and pool
shutdown.

The package is still pre-v1. Use it when you want a simple pgx-backed pool and
are comfortable with a small library that may still change. For mature
production pooling with a long track record, `pgxpool` is still the safer
default.

## Install

Requires Go 1.25 or newer.

```sh
go get github.com/cxons/cpool/pool
```

```go
import cpool "github.com/cxons/cpool/pool"
```

## Quick Start

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	cpool "github.com/cxons/cpool/pool"
)

func main() {
	ctx := context.Background()

	db := cpool.NewPool(cpool.Config{
		ConnString:  os.Getenv("DATABASE_URL"),
		MaxConn:     10,
		MaxIdle:     5,
		MaxLifetime: time.Hour,
	})
	defer db.Close(context.Background())

	if err := db.Ping(ctx); err != nil {
		log.Fatal(err)
	}
}
```

## Configuration

`cpool` does not currently fill in defaults for you, so pass explicit values.

```go
db := cpool.NewPool(cpool.Config{
	ConnString:  "postgres://user:password@localhost:5432/app",
	MaxConn:     10,
	MaxIdle:     5,
	MaxLifetime: time.Hour,
})
```

| Field | Description |
| --- | --- |
| `ConnString` | PostgreSQL connection string passed to `pgx.Connect`. |
| `MaxConn` | Maximum number of open connections. Use a positive value. |
| `MaxIdle` | Maximum number of idle connections kept for reuse. Use `0` to close released connections instead of keeping them idle. |
| `MaxLifetime` | Maximum age of a connection. A connection older than this is closed when released. Use a positive duration if you want reuse. |

## Query One Row

`QueryRow` acquires a connection and releases it after `Scan` finishes.

```go
var email string

err := db.QueryRow(
	ctx,
	"select email from users where id = $1",
	userID,
).Scan(&email)
if err != nil {
	return err
}
```

Scanning follows pgx behavior. For nullable columns, scan into a nullable Go
type such as `sql.NullString`, a pointer, or the relevant pgx/pgtype value.

## Query Multiple Rows

`Query` keeps a connection checked out while the returned rows are open. Always
close the rows, especially if you return before reading every row.

```go
rows, err := db.Query(ctx, "select id, email from users order by id")
if err != nil {
	return err
}
defer rows.Close()

for rows.Next() {
	var id int64
	var email string

	if err := rows.Scan(&id, &email); err != nil {
		return err
	}

	// Use id and email.
}

if err := rows.Err(); err != nil {
	return err
}
```

When `Next` reaches the end, `cpool` closes the rows and releases the
connection. Keeping `defer rows.Close()` is still recommended because it covers
early returns and errors.

`RowsWrapper` supports:

- `Next() bool`
- `Scan(dest ...any) error`
- `Err() error`
- `Values() ([]any, error)`
- `FieldDescriptions() []pgconn.FieldDescription`
- `Close()`

## Execute Commands

Use `Exec` for statements that do not return rows.

```go
tag, err := db.Exec(
	ctx,
	"insert into users (email) values ($1)",
	email,
)
if err != nil {
	return err
}

log.Println("rows affected:", tag.RowsAffected())
```

## Transactions

`Begin` checks out one connection and keeps it until the transaction is
committed or rolled back. Always finish every transaction with `Commit` or
`RollBack`.

```go
tx, err := db.Begin(ctx)
if err != nil {
	return err
}
defer tx.RollBack(context.Background())

if _, err := tx.Exec(ctx, "insert into accounts (name) values ($1)", name); err != nil {
	return err
}

if _, err := tx.Exec(ctx, "insert into audit_log (event) values ($1)", "account_created"); err != nil {
	return err
}

return tx.Commit(ctx)
```

`Commit` and `RollBack` only run once, so the common `defer tx.RollBack(...)`
pattern is safe after a successful commit.

## Connection Lifecycle

- `QueryRow`, `Exec`, and `Ping` acquire a connection and release it when the
  operation finishes.
- `Query` releases its connection when the rows are closed or fully consumed.
- `Begin` releases its connection after `Commit` or `RollBack`.
- If `Query` or `Begin` fails before returning a rows or transaction value, the
  acquired connection is released.
- `Close` marks the pool closed, wakes goroutines waiting for a connection, and
  closes idle connections.
- Connections already in use when `Close` is called are closed when they are
  returned to the pool.
- If a connection cannot be acquired or created, the operation returns an error
  such as `ErrMaxConn`, `ErrPoolClosed`, or the context error.
- Context cancellation is used while acquiring a connection and is passed to the
  underlying pgx operation.

## Errors

The package exposes these sentinel errors:

- `ErrMaxConn`
- `ErrDoubleRelease`
- `ErrMaxIdle`
- `ErrClosedConnection`
- `ErrNilConn`
- `ErrNilPgxConn`
- `ErrDestroyedConn`
- `ErrPoolClosed`

## Development

Run the test suite and race detector before releasing:

```sh
go test ./...
go test ./... -race
```

For release preparation and failure-mode checks, see
[docs/PUBLISHING.md](docs/PUBLISHING.md).
