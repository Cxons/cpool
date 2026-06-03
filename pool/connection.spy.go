package pool

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type spyConn struct {
	// for closing connections
	closedCalledCount int
	closed            bool
	closedErr         error
}

func (sc *spyConn) Close(ctx context.Context) error {
	sc.closed = true
	sc.closedCalledCount++
	return sc.closedErr
}
func (sc *spyConn) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return nil
}
func (sc *spyConn) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return nil, nil
}
func (sc *spyConn) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (sc *spyConn) Ping(ctx context.Context) error {
	return nil
}

func (sc *spyConn) Begin(ctx context.Context) (pgx.Tx, error) {
	return nil, nil
}
