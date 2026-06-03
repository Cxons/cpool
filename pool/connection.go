package pool

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type pgxInterface interface {
	Close(ctx context.Context) error
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Ping(ctx context.Context) error
	Begin(ctx context.Context) (pgx.Tx, error)
}

type realPgx struct {
	conn *pgx.Conn
}

func (rp *realPgx) Close(ctx context.Context) error {
	return rp.conn.Close(ctx)
}

func (rp *realPgx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return rp.conn.QueryRow(ctx, sql, args...)
}

func (rp *realPgx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return rp.conn.Query(ctx, sql, args...)
}

func (rp *realPgx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return rp.conn.Exec(ctx, sql, args...)
}
func (rp *realPgx) Ping(ctx context.Context) error {
	return rp.conn.Ping(ctx)
}

func (rp *realPgx) Begin(ctx context.Context) (pgx.Tx, error) {
	return rp.conn.Begin(ctx)
}

type conn struct {
	pgxConn   pgxInterface
	InUse     bool
	CreatedAt time.Time
	Bad       bool // checks if a connection is now bad and needs to be destroyed
	Destroyed bool
}

func (p *Pool) createConn(ctx context.Context) (*conn, error) {

	//update open count in a concurrent safe way
	p.mu.Lock()
	if p.openCount >= p.Config.MaxConn {
		p.mu.Unlock()
		return nil, ErrMaxConn
	}
	p.openCount++
	p.mu.Unlock()

	// create the connection
	pgxconn, err := pgx.Connect(ctx, p.Config.ConnString)
	if err != nil {
		p.mu.Lock()
		p.openCount--
		p.mu.Unlock()
		return nil, err
	}

	return &conn{
		pgxConn: &realPgx{
			conn: pgxconn,
		},
		CreatedAt: time.Now(),
		InUse:     true,
	}, nil

}
