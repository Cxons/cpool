package pool

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5"
)

type RowWrapper struct {
	pool  *Pool
	ctx   context.Context
	query string
	args  []any
}

type RowsWrapper struct {
	pool *Pool
	conn *conn
	rows pgx.Rows

	once sync.Once
}

type Tx struct {
	pool *Pool
	conn *conn
	tx   pgx.Tx

	once sync.Once
}

func (p *Pool) withConn(ctx context.Context, fn func(*conn) error) error {
	conn, err := p.acquire(ctx)
	if err != nil {
		return err
	}
	defer p.release(ctx, conn)
	return fn(conn)
}
